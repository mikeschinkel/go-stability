//stability:spec v0.1

package stability

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// ChangelogPath is where a module keeps its changelog, relative to the
// module's root.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const ChangelogPath = dt.RelFilepath("CHANGELOG.md")

// unreleased is the heading for changes whose version isn't decided.
const unreleased = "Unreleased"

var (
	// sectionRegex matches "## v1.2.0 (2024-01-15)", "## [1.2.0] - 2024-01-15"
	// and "## Unreleased".
	sectionRegex   = regexp.MustCompile(`(?i)^##\s+\[?(?:(unreleased)|v?(\d+\.\d+\.\d+))\]?(?:\s.*)?$`)
	headingRegex   = regexp.MustCompile(`^#{1,2}\s`)
	fenceRegex     = regexp.MustCompile("^\\s{0,3}(```|~~~)")
	groupRegex     = regexp.MustCompile(`^#{1,3}\s`)
	backticksRegex = regexp.MustCompile("`+")
	markdownRegex  = regexp.MustCompile("[\\\\*_<>\\[\\]`]")
)

// ChangelogCheck is how a changelog matches what changed.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ChangelogCheck struct {
	// Contract: inherit
	Problems []Problem
	// Entries is how many entries are missing.
	//
	// Contract: inherit
	Entries int
	// Content is the changelog with a draft of each missing entry.
	//
	// Contract: inherit
	Content []byte
}

// changelogSection is one release's part of a changelog.
type changelogSection struct {
	version    dt.Version // Empty for unreleased changes.
	start, end int        // Line numbers from 0. The start is the heading.
}

type changelogReader struct {
	comparison Comparison
	lines      []string
	sections   []changelogSection
}

// CheckChangelog reports each change to something with a contract that the
// changelog doesn't name, and drafts an entry for it. Entries belong under a
// heading for the version to be released, or under "## Unreleased" until it is
// decided. The data is empty when the module has no changelog. The date is
// for the heading of a new section.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c Comparison) CheckChangelog(data []byte, date Date) (check ChangelogCheck) {
	var spans []string
	var missing []Change
	var heading, line int

	newline := "\n"
	if strings.Contains(string(data), "\r\n") {
		newline = "\r\n"
	}
	r := changelogReader{comparison: c}
	check.Content = data
	if c.From == nil {
		// Nothing was promised before the first release.
		goto end
	}
	r.lines = strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	r.readSections()
	check.Problems = r.checkHeadings()
	for _, section := range r.sections {
		spans = append(spans, codeSpans(strings.Join(r.lines[section.start:section.end], "\n"))...)
	}
	missing = c.unnamed(spans)
	heading = r.target()
	if heading >= 0 {
		line = heading + 1
	}
	for _, name := range changeNames(missing) {
		check.Entries++
		check.Problems = append(check.Problems, Problem{
			Kind: MissingEntry, File: ChangelogPath, Line: line, Symbol: name,
			Message: "changed since " + string(c.From.Version) + " and has no entry: " + describeChanges(missing, name),
		})
	}
	if check.Entries > 0 {
		r.draft(missing, date)
		check.Content = []byte(strings.ReplaceAll(strings.Join(r.lines, "\n"), "\n", newline))
	}
end:
	return check
}

// readSections finds the sections for changes since the earlier release.
func (r *changelogReader) readSections() {
	var open, fenced bool
	var section changelogSection

	finish := func(end int) {
		if open {
			section.end = end
			r.sections = append(r.sections, section)
		}
		open = false
	}
	for i, line := range r.lines {
		if fenceRegex.MatchString(line) {
			fenced = !fenced
		}
		if fenced || !headingRegex.MatchString(line) {
			continue
		}
		finish(i)
		match := sectionRegex.FindStringSubmatch(strings.TrimSpace(line))
		if match == nil {
			continue
		}
		section = changelogSection{start: i}
		if match[2] != "" {
			section.version = dt.Version("v" + match[2])
		}
		open = r.isPending(section.version)
	}
	finish(len(r.lines))
}

// isPending reports whether a section holds changes that aren't released.
func (r *changelogReader) isPending(version dt.Version) (pending bool) {
	switch {
	case version == "":
		pending = true
	case r.comparison.To != "":
		pending = version == r.comparison.To
	default:
		pending = versionBefore(r.comparison.From.Version, version)
	}
	return pending
}

// checkHeadings reports a heading that doesn't suit the release.
func (r *changelogReader) checkHeadings() (problems []Problem) {
	needed := r.comparison.Needs
	for _, section := range r.sections {
		message := ""
		switch {
		case section.version == "" && r.comparison.To != "":
			message = "rename ## " + unreleased + " to ## " + string(r.comparison.To) + " before you tag the release"
		case section.version == "" || r.comparison.To != "" || needed == "":
			continue
		case bumpBetween(r.comparison.From.Version, section.version).rank() < needed.rank():
			message = string(section.version) + " is too small; the changes since " + string(r.comparison.From.Version) + " need at least " + string(needed.next(r.comparison.From.Version))
		}
		if message != "" {
			problems = append(problems, Problem{Kind: WrongHeading, File: ChangelogPath, Line: section.start + 1, Message: message})
		}
	}
	return problems
}

// target returns the line of the heading that new entries go under, or -1.
func (r *changelogReader) target() (line int) {
	line = -1
	for _, section := range r.sections {
		if line < 0 || section.version == r.comparison.To {
			line = section.start
		}
	}
	return line
}

// codeSpans returns the text of each code span: what is between two runs of
// the same number of backticks.
func codeSpans(text string) (spans []string) {
	runs := backticksRegex.FindAllStringIndex(text, -1)
	for i := 0; i < len(runs); i++ {
		for j := i + 1; j < len(runs); j++ {
			if runs[j][1]-runs[j][0] == runs[i][1]-runs[i][0] {
				spans = append(spans, strings.TrimSpace(text[runs[i][1]:runs[j][0]]))
				i = j
				break
			}
		}
	}
	return spans
}

// unnamed returns the changes that need an entry and that no code span names.
func (c Comparison) unnamed(spans []string) (missing []Change) {
	for _, change := range c.Changes {
		if change.needsEntry() && !c.isPartOfAddition(change) && !slices.ContainsFunc(spans, func(span string) bool {
			return c.names(span, change)
		}) {
			missing = append(missing, change)
		}
	}
	return missing
}

// needsEntry reports whether anybody could care. New text matters to nobody
// yet, and there can be a lot of it.
func (c Change) needsEntry() bool {
	return c.Level != "" && (c.Kind != Added || !c.isText)
}

// isPartOfAddition reports whether the thing that a change is part of is new
// too, so that one entry covers both.
func (c Comparison) isPartOfAddition(change Change) bool {
	return change.parent != "" && change.Kind == Added && slices.ContainsFunc(c.Changes, func(other Change) bool {
		return other.Kind == Added && other.Package == change.Package && other.name == change.parent
	})
}

// names reports whether a code span names what changed: `Open`, `Open()`,
// `Open(name)`, `store.Open`, or its import path and name. The package is
// needed when two of them changed something with the same name.
func (c Comparison) names(span string, change Change) (named bool) {
	name := changelogName(change.name)
	if change.Package == "" {
		named = span == name
		goto end
	}
	span, _, _ = strings.Cut(span, "(")
	span = strings.TrimPrefix(strings.TrimSpace(span), "*")
	switch span {
	case change.packageName + "." + name, change.Package + "." + name:
		named = true
	case name:
		named = !slices.ContainsFunc(c.Changes, func(other Change) bool {
			return other.name == change.name && other.Package != "" && other.Package != change.Package
		})
	}
end:
	return named
}

// changelogName returns a name on one line, as an entry gives it.
func changelogName(name string) string {
	quoted := strconv.Quote(name)
	return strings.TrimSpace(strings.ReplaceAll(quoted[1:len(quoted)-1], `\"`, `"`))
}

// title names what changed in a drafted entry.
func (c Change) title() (title string) {
	title = changelogName(c.name)
	if c.packageName != "" {
		title = c.packageName + "." + title
	}
	return title
}

// changeNames returns what changed, sorted and each once.
func changeNames(changes []Change) (names []string) {
	for _, change := range changes {
		names = append(names, change.title())
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// describeChanges says everything that happened to one thing.
func describeChanges(changes []Change, name string) string {
	var parts []string

	for _, change := range changes {
		if change.title() == name && !slices.Contains(parts, change.describe()) {
			parts = append(parts, change.describe())
		}
	}
	return strings.Join(parts, "; ")
}

func (c Change) describe() (text string) {
	text = c.Message
	if c.Kind == Broken {
		text = "breaking: " + text
	}
	if c.group() == "Deprecated" {
		text = "deprecated"
		if c.new.UseInstead != "" {
			text += ", use " + c.new.UseInstead + " instead"
		}
		if c.new.RemoveAfter != "" {
			text += "; it stays until at least " + string(c.new.RemoveAfter)
		}
	}
	return text
}

// group returns the heading that a change's entry goes under.
func (c Change) group() (name string) {
	name = "Changed"
	switch {
	case c.Kind == Added:
		name = "Added"
	case c.Kind == Removed:
		name = "Removed"
	case c.Kind == Relabeled && c.new != nil && c.new.Stability == Deprecated:
		name = "Deprecated"
	}
	return name
}

// draft adds an entry for each change to the lines.
func (r *changelogReader) draft(changes []Change, date Date) {
	var entries []string

	start := r.target()
	if start < 0 {
		start = r.addSection(date)
	}
	for _, group := range []string{"Added", "Changed", "Deprecated", "Removed"} {
		entries = nil
		for _, name := range changeNames(changes) {
			first := changes[slices.IndexFunc(changes, func(c Change) bool { return c.title() == name })]
			if strongestGroup(changes, name) == group {
				entries = append(entries, "- "+codeSpan(name)+" ("+string(first.Level)+") - "+escapeMarkdown(describeChanges(changes, name)))
			}
		}
		if len(entries) > 0 {
			r.addEntries(start, "### "+group, entries)
		}
	}
}

// strongestGroup returns the group for everything that happened to one thing.
func strongestGroup(changes []Change, name string) (group string) {
	for _, change := range changes {
		if change.title() == name && (group == "" || group == "Changed") {
			group = change.group()
		}
	}
	return group
}

// addSection adds a heading above the newest release and returns its line.
func (r *changelogReader) addSection(date Date) (start int) {
	heading := "## " + unreleased
	if r.comparison.To != "" {
		heading = "## " + string(r.comparison.To) + " (" + string(date) + ")"
	}
	if strings.TrimSpace(strings.Join(r.lines, "")) == "" {
		r.lines = []string{"# Changelog", "", heading, ""}
		start = 2
		goto end
	}
	start = len(r.lines)
	for i := len(r.lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(r.lines[i], "## ") && sectionRegex.MatchString(strings.TrimSpace(r.lines[i])) {
			start = i
		}
	}
	if start == len(r.lines) {
		// No release has a section yet.
		start = r.lastLine(0, start) + 1
		r.lines = slices.Insert(r.lines, start, "", heading)
		start++
		goto end
	}
	r.lines = slices.Insert(r.lines, start, heading, "")
end:
	return start
}

// addEntries adds entries under a group's heading in the section that starts
// at a line, and adds the heading if there is none.
func (r *changelogReader) addEntries(start int, heading string, entries []string) {
	var place int

	end := r.sectionEnd(start+1, headingRegex)
	group := slices.IndexFunc(r.lines[start:end], func(line string) bool {
		return strings.EqualFold(strings.TrimSpace(line), heading)
	})
	if group < 0 {
		place = r.lastLine(start, end) + 1
		r.lines = slices.Insert(r.lines, place, append([]string{"", heading, ""}, entries...)...)
		goto end
	}
	place = r.lastLine(start+group, min(end, r.sectionEnd(start+group+1, groupRegex))) + 1
	if place == start+group+1 {
		entries = append([]string{""}, entries...)
	}
	r.lines = slices.Insert(r.lines, place, entries...)
end:
}

// sectionEnd returns the next line that matches heading and isn't code.
func (r *changelogReader) sectionEnd(start int, heading *regexp.Regexp) (end int) {
	var fenced bool

	for end = start; end < len(r.lines); end++ {
		if fenceRegex.MatchString(r.lines[end]) {
			fenced = !fenced
		}
		if !fenced && heading.MatchString(r.lines[end]) {
			goto end
		}
	}
end:
	return end
}

// lastLine returns the last line with text from start up to end.
func (r *changelogReader) lastLine(start, end int) (last int) {
	last = start
	for i := start; i < end; i++ {
		if strings.TrimSpace(r.lines[i]) != "" {
			last = i
		}
	}
	return last
}

// codeSpan returns text as a Markdown code span, which needs more backticks
// around it than it has inside.
func codeSpan(text string) (span string) {
	fence := "`"
	for strings.Contains(text, fence) {
		fence += "`"
	}
	span = fence + text + fence
	if len(fence) > 1 {
		span = fence + " " + text + " " + fence
	}
	return span
}

func escapeMarkdown(text string) string {
	return markdownRegex.ReplaceAllString(text, `\$0`)
}
