//stability:spec v0.1

package stability

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/mod/semver"
)

// ChangeKind says how something with a contract changed between two releases.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ChangeKind string

// The kinds of Change.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Contract: inherit
	Added ChangeKind = "added"
	// Contract: inherit
	Removed ChangeKind = "removed"
	// Broken is a change that can break someone who depends on it.
	//
	// Contract: inherit
	Broken ChangeKind = "broken"
	// Extended is a change that breaks nobody.
	//
	// Contract: inherit
	Extended ChangeKind = "extended"
	// Relabeled is a change to the contract itself.
	//
	// Contract: inherit
	Relabeled ChangeKind = "relabeled"
)

// Change is one difference between two releases in something with a contract.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Change struct {
	// Contract: inherit
	Kind ChangeKind `json:"kind"`
	// Contract: inherit
	File dt.RelFilepath `json:"file"`
	// Contract: inherit
	Line int `json:"line,omitempty"` // Zero when it is no longer in the file.
	// Contract: inherit
	Symbol string `json:"symbol"`
	// Package is the import path of a Go symbol's package.
	//
	// Contract: inherit
	Package string `json:"package,omitempty"`
	// Level is the one in the earlier release, or for something added its
	// first. It is empty when nothing was promised.
	//
	// Contract: inherit
	Level Level `json:"level,omitempty"`
	// Needs is the smallest release the change may be part of.
	//
	// Contract: inherit
	Needs Bump `json:"needs,omitempty"`
	// Contract: inherit
	Message string `json:"message,omitempty"`

	old, new *Contract
	// What a changelog calls it, and the thing it is a member of.
	name, packageName, parent string
	isText                    bool
	// protocol is the stable or provisional protocol that a broken format is
	// part of.
	protocol string
}

// noticeReleases is how many minor releases something deprecated must stay
// for, however long they take.
const noticeReleases = 2

// judge decides which release each change may be part of, and which changes
// break a promise.
type judge struct {
	from     Release
	to       dt.Version // Empty when the next version isn't known.
	bump     Bump       // The largest part of the version the release can raise.
	today    Date
	releases []dt.Version // Every release of the module so far.
}

// promised returns the level whose promise a contract keeps. Something
// deprecated keeps the one it had until it is removed.
func (c *Contract) promised() (level Level) {
	if c == nil {
		goto end
	}
	level = c.Stability
	if level == Deprecated {
		level = c.DeprecatedFrom
	}
end:
	return level
}

// binding reports whether the level promises compatibility.
func (l Level) binding() bool {
	return l == Stable || l == Obsolete || l == Provisional
}

func (j judge) judge(change *Change) (problems []Problem) {
	switch change.Kind {
	case Added:
		change.Level = change.new.promised()
		change.Needs = j.additionNeeds(change.Level)
	case Extended:
		change.Level = change.old.promised()
		change.Needs = j.additionNeeds(change.Level)
	case Removed:
		change.Level = change.old.promised()
		change.Needs = j.removalNeeds(change.Level)
		problems = j.removal(*change)
	case Broken:
		change.Level = change.old.promised()
		change.Needs = j.breakNeeds(change.Level)
		if change.protocol != "" && change.Level.binding() {
			problems = append(problems, change.problem(ProtocolBroken, change.Message+"; this breaks protocol "+change.protocol+", so leave the format as it was and make the change in a new version of the protocol"))
		}
	case Relabeled:
		change.Level = change.old.promised()
		change.Needs = largerBump(j.additionNeeds(change.Level), j.additionNeeds(change.new.promised()))
		problems = j.relabeling(*change)
	}
	if change.Level == "" {
		// Nothing was promised.
		change.Needs = ""
	}
	if len(problems) == 0 && change.Needs.rank() > j.bump.rank() {
		problems = append(problems, change.problem(ReleaseTooSmall, change.Message+"; it is "+string(change.Level)+", so this needs a "+string(change.Needs)+" release"+j.instead(change.Needs)))
	}
	return problems
}

// instead names the versions that would and wouldn't do.
func (j judge) instead(needs Bump) (text string) {
	text = " (" + string(needs.next(j.from.Version)) + ")"
	if j.to != "" {
		text = " (" + string(needs.next(j.from.Version)) + ", not " + string(j.to) + ")"
	}
	return text
}

func (j judge) additionNeeds(level Level) (needs Bump) {
	needs = Patch
	if level.binding() && !isUnstable(j.from.Version) {
		needs = Minor
	}
	return needs
}

func (j judge) breakNeeds(level Level) (needs Bump) {
	needs = Patch
	switch {
	case !level.binding():
	case isUnstable(j.from.Version):
		needs = Minor
	default:
		needs = Major
	}
	return needs
}

func (j judge) removalNeeds(level Level) (needs Bump) {
	switch level {
	case Stable, Obsolete:
		needs = j.breakNeeds(level)
	case Provisional, Experimental:
		needs = Minor
	case Internal, Deprecated:
		needs = Patch
	}
	return needs
}

// removal reports something removed without the notice it was promised.
func (j judge) removal(change Change) (problems []Problem) {
	c := change.old
	switch {
	case c == nil:
	case c.Stability != Deprecated:
		if c.Stability.binding() {
			problems = append(problems, change.problem(RemovedWithoutNotice, "removed, but it was "+string(c.Stability)+" in "+string(j.from.Version)+
				"; put it back and deprecate it first, with "+strconv.Itoa(c.Stability.NoticeMonths())+" months of notice"))
		}
	case j.today.Before(c.RemoveAfter):
		problems = append(problems, change.problem(RemovedTooSoon, "removed, but its contract keeps it until "+string(c.RemoveAfter)))
	case c.DeprecatedFrom.binding() && j.releasesSince(c) < noticeReleases:
		problems = append(problems, change.problem(RemovedTooSoon, "removed, but it must stay for "+strconv.Itoa(noticeReleases)+
			" minor releases after "+string(c.Deprecated.Version)+", and this is number "+strconv.Itoa(j.releasesSince(c))))
	case c.RemoveVersion != "" && versionBefore(j.target(), c.RemoveVersion):
		problems = append(problems, change.problem(RemovedTooSoon, "removed, but its contract keeps it until "+string(c.RemoveVersion)))
	}
	return problems
}

// target is the version being released, or the next one of the size assumed.
func (j judge) target() (version dt.Version) {
	version = j.to
	if version == "" {
		version = j.bump.next(j.from.Version)
	}
	return version
}

// releasesSince counts the minor releases after the one that deprecated
// something, including the one being made.
func (j judge) releasesSince(c *Contract) (count int) {
	var lines []string

	if c.Deprecated == nil {
		// The contract was invalid, so there is nothing to count from.
		count = noticeReleases
		goto end
	}
	for _, version := range append(slices.Clone(j.releases), j.target()) {
		line := semver.MajorMinor(string(version))
		if semver.Compare(line, semver.MajorMinor(string(c.Deprecated.Version))) > 0 && !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}
	count = len(lines)
end:
	return count
}

// relabeling reports a new contract that takes back what the old one promised.
func (j judge) relabeling(change Change) (problems []Problem) {
	before, after := change.old, change.new
	was := " in " + string(j.from.Version)
	switch {
	case before == nil:
	case after == nil:
		if before.promised().binding() {
			problems = append(problems, change.problem(PromiseLowered, "was "+string(before.promised())+was+" and has no contract now"))
		}
	case after.Stability != Deprecated:
		if before.promised().binding() && after.Stability.rank() < before.promised().rank() {
			problems = append(problems, change.problem(PromiseLowered, "was "+string(before.promised())+was+" and is "+string(after.Stability)+
				" now; to stop promising it, deprecate it"))
		}
	case before.Stability != Deprecated:
		problems = j.deprecation(change)
	default:
		problems = j.changedNotice(change)
	}
	return problems
}

// deprecation checks a new deprecation against the earlier release.
func (j judge) deprecation(change Change) (problems []Problem) {
	before, after := change.old, change.new
	if after.DeprecatedFrom != "" && before.Stability != "" && after.DeprecatedFrom != before.Stability {
		problems = append(problems, change.problem(NoticeChanged, "deprecated from "+string(after.DeprecatedFrom)+", but it was "+
			string(before.Stability)+" in "+string(j.from.Version)))
	}
	if after.Deprecated != nil && (!versionBefore(j.from.Version, after.Deprecated.Version) || after.Deprecated.Date.Before(j.from.Date)) {
		problems = append(problems, change.problem(NoticeChanged, "deprecated in "+after.Deprecated.String()+", but it wasn't deprecated yet in "+j.from.String()))
	}
	return problems
}

// changedNotice reports a deprecation whose notice became shorter.
func (j judge) changedNotice(change Change) (problems []Problem) {
	before, after := change.old, change.new
	was := " in " + string(j.from.Version)
	if after.RemoveAfter != "" && after.RemoveAfter.Before(before.RemoveAfter) {
		problems = append(problems, change.problem(NoticeChanged, "RemoveAfter is "+string(after.RemoveAfter)+", but it was "+string(before.RemoveAfter)+was))
	}
	if after.RemoveVersion != "" && before.RemoveVersion != "" && versionBefore(after.RemoveVersion, before.RemoveVersion) {
		problems = append(problems, change.problem(NoticeChanged, "RemoveVersion is "+string(after.RemoveVersion)+", but it was "+string(before.RemoveVersion)+was))
	}
	if after.DeprecatedFrom != "" && before.DeprecatedFrom != "" && after.DeprecatedFrom != before.DeprecatedFrom {
		problems = append(problems, change.problem(NoticeChanged, "deprecated from "+string(after.DeprecatedFrom)+", but it was deprecated from "+string(before.DeprecatedFrom)+was))
	}
	if after.Deprecated != nil && before.Deprecated != nil && after.Deprecated.Before(*before.Deprecated) {
		problems = append(problems, change.problem(NoticeChanged, "deprecated in "+after.Deprecated.String()+", but it was deprecated in "+before.Deprecated.String()+was))
	}
	return problems
}

func (c Change) problem(kind ProblemKind, message string) Problem {
	return Problem{Kind: kind, File: c.File, Line: c.Line, Symbol: c.Symbol, Message: message}
}

// relabeled returns the change to a contract, if there is one.
func relabeled(change Change) (changes []Change) {
	before, after := change.old, change.new
	if before == nil || (after != nil && sameContract(*before, *after)) {
		goto end
	}
	change.Kind = Relabeled
	change.Message = "contract changed"
	if after != nil && after.Stability != before.Stability {
		change.Message = "changed from " + string(before.Stability) + " to " + string(after.Stability)
	}
	changes = append(changes, change)
end:
	return changes
}

// sameContract reports whether two contracts promise the same. A note, a
// replacement and the first release promise nothing.
func sameContract(a, b Contract) bool {
	return a.Stability == b.Stability && a.DeprecatedFrom == b.DeprecatedFrom && a.RemoveAfter == b.RemoveAfter &&
		a.RemoveVersion == b.RemoveVersion && sameRelease(a.Deprecated, b.Deprecated)
}

func sameRelease(a, b *Release) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func sortChanges(changes []Change) {
	slices.SortStableFunc(changes, func(a, b Change) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Symbol, b.Symbol))
	})
}
