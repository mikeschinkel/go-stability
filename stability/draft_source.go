package stability

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

// noSlot is the parent of a slot that has none.
const noSlot = -1

// deprecatedRegex finds the paragraph Go tools read as a deprecation notice.
var deprecatedRegex = regexp.MustCompile(`(?m)^Deprecated: `)

// source is a Go file as it was read.
type source struct {
	text       []byte
	fset       *token.FileSet
	file       *ast.File
	slots      []draftSlot
	directives int
}

// draftSlot is a place in a Go file for a contract. A parent's slot comes
// before those of its members.
type draftSlot struct {
	place
	name     string
	owner    string // The type a method belongs to.
	method   bool
	group    bool
	declared bool // It has a contract, even an invalid one.
	parent   int
}

// insertion is text to add before an offset.
type insertion struct {
	offset int
	text   string
}

// sourceDrafter adds contracts to one Go file.
type sourceDrafter struct {
	source
	info       File
	since      Release
	internal   []string // Types whose methods must be internal.
	newline    string
	contracted []bool // Whether each slot has, or now gets, a contract.
	insertions []insertion
	skipped    []DraftSkip
}

func draftSource(src source, info File, internal []string, since Release) (file DraftFile, skipped []DraftSkip) {
	d := sourceDrafter{source: src, info: info, since: since, internal: internal, newline: "\n"}
	file.Path = info.Path
	if bytes.Contains(src.text, []byte("\r\n")) {
		d.newline = "\r\n"
	}
	if !d.needsDraft() {
		goto end
	}
	switch {
	case ast.IsGenerated(src.file):
		d.skip(src.file.Package, "", "the file is generated, so add its contracts to the generator, or mark it //stability:none there")
		goto end
	case info.SpecVersion == "" && src.directives > 0:
		d.skip(src.file.Package, "", "fix the file's //stability: line first")
		goto end
	}
	d.contracted = make([]bool, len(d.slots))
	for i, slot := range d.slots {
		d.contracted[i] = d.fill(slot)
	}
	file.Contracts = len(d.insertions)
	if file.Contracts == 0 {
		goto end
	}
	if src.directives == 0 {
		d.addSpec()
	}
	file.Content = d.apply()
end:
	return file, d.skipped
}

// needsDraft reports whether an exported symbol has no contract.
func (d *sourceDrafter) needsDraft() bool {
	return slices.ContainsFunc(d.slots, func(slot draftSlot) bool {
		return !slot.declared && !slot.group
	})
}

// fill adds a contract to the slot if it needs one, and reports whether it has
// one now.
func (d *sourceDrafter) fill(slot draftSlot) (contracted bool) {
	var offset int
	var indent string
	var lines []string
	var placed bool

	switch {
	case slot.declared:
		contracted = true
		goto end
	case slot.group && !d.groupNeeds(slot):
		goto end
	case slot.parent != noSlot && !d.contracted[slot.parent]:
		// The parent was skipped, and its members with it.
		goto end
	case slot.doc != nil && deprecatedRegex.MatchString(slot.doc.Text()):
		d.skip(slot.pos, slot.name, "its comment says it is deprecated, so write its contract by hand")
		goto end
	}
	indent, placed = d.indent(slot.pos)
	if !placed {
		d.skip(slot.pos, slot.name, "it isn't at the start of a line, so there is no place for a comment")
		goto end
	}
	offset = d.offsetFor(slot)
	if slices.ContainsFunc(d.insertions, func(in insertion) bool { return in.offset == offset }) {
		// Names declared together, such as A, B int, share a comment.
		contracted = true
		goto end
	}
	lines = d.contractLines(slot)
	d.insertions = append(d.insertions, insertion{offset: offset, text: d.join(indent, lines)})
	contracted = true
end:
	return contracted
}

// groupNeeds reports whether a member of the group has no contract.
func (d *sourceDrafter) groupNeeds(group draftSlot) bool {
	return slices.ContainsFunc(d.slots, func(slot draftSlot) bool {
		return slot.parent != noSlot && d.slots[slot.parent].pos == group.pos && d.slots[slot.parent].group && !slot.declared
	})
}

func (d *sourceDrafter) contractLines(slot draftSlot) (lines []string) {
	level := Experimental
	if slot.method && slices.Contains(d.internal, slot.owner) {
		level = Internal
	}
	text, directives := splitDoc(slot.doc)
	if len(text) > 0 && !isBlankComment(text[len(text)-1]) {
		lines = append(lines, "//")
	}
	if slot.parent != noSlot {
		lines = append(lines, "// Contract: inherit")
	} else {
		lines = append(lines, "// Contract:", "// - "+StabilityField+": "+string(level), "// - "+SinceField+": "+d.since.String())
	}
	if len(directives) > 0 {
		lines = append(lines, "//")
	}
	return lines
}

// splitDoc separates the directives, such as //go:embed, that end a doc
// comment, because gofmt keeps them last.
func splitDoc(doc *ast.CommentGroup) (text, directives []*ast.Comment) {
	var end int

	if doc == nil {
		goto end
	}
	end = len(doc.List)
	for end > 0 && directiveRegex.MatchString(doc.List[end-1].Text) {
		end--
	}
	text = doc.List[:end]
	directives = doc.List[end:]
end:
	return text, directives
}

func isBlankComment(c *ast.Comment) bool {
	return blankRegex.MatchString(c.Text)
}

// offsetFor returns where the slot's contract goes: after its comment's text,
// or above the declaration.
func (d *sourceDrafter) offsetFor(slot draftSlot) (offset int) {
	text, directives := splitDoc(slot.doc)
	switch {
	case len(directives) > 0:
		offset = d.lineStart(directives[0].Pos())
	case len(text) > 0:
		offset = d.nextLine(text[len(text)-1].End())
	default:
		offset = d.lineStart(slot.pos)
	}
	return offset
}

// indent returns the white space before pos, and false when anything else is
// before it on its line.
func (d *sourceDrafter) indent(pos token.Pos) (indent string, first bool) {
	indent = string(d.text[d.lineStart(pos):d.offset(pos)])
	first = strings.TrimSpace(indent) == ""
	return indent, first
}

func (d *sourceDrafter) offset(pos token.Pos) int {
	return d.fset.PositionFor(pos, false).Offset
}

func (d *sourceDrafter) lineStart(pos token.Pos) int {
	return bytes.LastIndexByte(d.text[:d.offset(pos)], '\n') + 1
}

func (d *sourceDrafter) nextLine(pos token.Pos) int {
	start := d.offset(pos)
	return start + bytes.IndexByte(d.text[start:], '\n') + 1
}

func (d *sourceDrafter) join(indent string, lines []string) string {
	var sb strings.Builder

	for _, line := range lines {
		sb.WriteString(indent)
		sb.WriteString(line)
		sb.WriteString(d.newline)
	}
	return sb.String()
}

// addSpec states the spec version above the package line and its comment.
func (d *sourceDrafter) addSpec() {
	pos := d.file.Package
	if d.file.Doc != nil {
		pos = d.file.Doc.Pos()
	}
	d.insertions = append(d.insertions, insertion{
		offset: d.lineStart(pos),
		text:   "//stability:spec " + string(newestSpec()) + d.newline + d.newline,
	})
}

// apply returns the file with the insertions made. A file that gofmt would
// leave alone stays that way.
func (d *sourceDrafter) apply() (text []byte) {
	var last int

	slices.SortStableFunc(d.insertions, func(a, b insertion) int { return a.offset - b.offset })
	for _, in := range d.insertions {
		text = append(text, d.text[last:in.offset]...)
		text = append(text, in.text...)
		last = in.offset
	}
	text = append(text, d.text[last:]...)
	before, err := format.Source(d.text)
	if err != nil || !bytes.Equal(before, d.text) {
		goto end
	}
	before, err = format.Source(text)
	if err == nil {
		text = before
	}
end:
	return text
}

func (d *sourceDrafter) skip(pos token.Pos, name, message string) {
	d.skipped = append(d.skipped, DraftSkip{File: d.info.Path, Line: lineOf(d.fset, pos), Symbol: name, Message: message})
}
