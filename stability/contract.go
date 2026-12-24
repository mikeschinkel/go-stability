//stability:spec v0.1

package stability

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// The fields a Contract: block can hold.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Contract: inherit
	StabilityField = "Stability"
	// Contract: inherit
	SinceField = "Since"
	// Contract: inherit
	DeprecatedField = "Deprecated"
	// Contract: inherit
	DeprecatedFromField = "DeprecatedFrom"
	// Contract: inherit
	RemoveAfterField = "RemoveAfter"
	// Contract: inherit
	RemoveVersionField = "RemoveVersion"
	// Contract: inherit
	UseInsteadField = "UseInstead"
	// Contract: inherit
	NoteField = "Note"
)

// Fields returns every contract field in the order the spec lists them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Fields() []string {
	return []string{
		StabilityField, SinceField, DeprecatedField, DeprecatedFromField,
		RemoveAfterField, RemoveVersionField, UseInsteadField, NoteField,
	}
}

var trailingCommentRegex = regexp.MustCompile(`\s*(^|\s)//.*$`)

// Contract is a symbol's stability contract. A field that is absent, or whose
// value is invalid, is empty.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Contract struct {
	// Contract: inherit
	Stability Level `json:"stability"`
	// Contract: inherit
	Since *Release `json:"since,omitempty"`
	// Contract: inherit
	Deprecated *Release `json:"deprecated,omitempty"`
	// Contract: inherit
	DeprecatedFrom Level `json:"deprecated_from,omitempty"`
	// Contract: inherit
	RemoveAfter Date `json:"remove_after,omitempty"`
	// Contract: inherit
	RemoveVersion dt.Version `json:"remove_version,omitempty"`
	// Contract: inherit
	UseInstead string `json:"use_instead,omitempty"`
	// Contract: inherit
	Note string `json:"note,omitempty"`
}

func isField(name string) bool {
	return slices.Contains(Fields(), name)
}

// contractReader turns a block's fields into a Contract and checks it.
type contractReader struct {
	contract Contract
	block    block
	lines    map[string]int // line of each known field, valid or not
	problems []Problem
	source   contractSource
}

// contractSource is what a contract is written in, which decides how problems
// name its fields and the thing it covers.
type contractSource struct {
	noun      string              // What has the contract.
	fieldName func(string) string // How the source spells a field.
	comments  bool                // A // comment could follow a value.
}

var goSource = contractSource{noun: "symbol", fieldName: func(name string) string { return name }, comments: true}

func readContract(b block, source contractSource) (c *Contract, problems []Problem) {
	var r contractReader

	r.block = b
	r.source = source
	r.lines = map[string]int{}
	for _, f := range b.fields {
		r.readField(f)
	}
	r.checkRequired()
	r.checkAllowed()
	r.checkOrder()
	r.checkNotice()
	return &r.contract, r.problems
}

func (r *contractReader) readField(f blockField) {
	var seen bool

	if !isField(f.name) {
		r.add(UnknownField, f.line, "unknown field "+f.name+r.suggestField(f.name))
		goto end
	}
	_, seen = r.lines[f.name]
	if seen {
		r.add(DuplicateField, f.line, r.name(f.name)+" is given twice")
		goto end
	}
	r.lines[f.name] = f.line
	if f.value == "" {
		// The block reader reported it.
		goto end
	}
	if r.source.comments && f.name != NoteField && trailingCommentRegex.MatchString(f.value) {
		r.add(TrailingComment, f.line, "a // comment can't follow "+f.name+"'s value; use a Note field")
		f.value = trailingCommentRegex.ReplaceAllString(f.value, "")
	}
	r.readValue(f)
end:
	return
}

// suggestField names the field that differs from name only in its case.
func (r *contractReader) suggestField(name string) (hint string) {
	for _, field := range Fields() {
		if strings.EqualFold(field, name) {
			hint = "; did you mean " + r.name(field) + "?"
		}
	}
	return hint
}

func (r *contractReader) readValue(f blockField) {
	switch f.name {
	case StabilityField:
		r.contract.Stability = r.level(f)
	case SinceField:
		r.contract.Since = r.release(f)
	case DeprecatedField:
		r.contract.Deprecated = r.release(f)
	case DeprecatedFromField:
		r.contract.DeprecatedFrom = r.priorLevel(f)
	case RemoveAfterField:
		r.contract.RemoveAfter = r.date(f)
	case RemoveVersionField:
		r.contract.RemoveVersion = r.version(f)
	case UseInsteadField:
		r.contract.UseInstead = f.value
	case NoteField:
		r.contract.Note = f.value
	}
}

func (r *contractReader) level(f blockField) (level Level) {
	var err error

	level, err = ParseLevel(f.value)
	if err != nil {
		r.add(UnknownLevel, f.line, "unknown level "+quote(f.value)+" in "+r.name(f.name)+"; use one of "+levelNames(Levels()))
	}
	return level
}

func (r *contractReader) priorLevel(f blockField) (level Level) {
	level = r.level(f)
	if level == Deprecated {
		r.add(UnknownLevel, f.line, r.name(DeprecatedFromField)+" is the level before the "+r.source.noun+" was deprecated, so it can't be deprecated")
		level = ""
	}
	return level
}

func (r *contractReader) release(f blockField) (release *Release) {
	var parsed Release
	var err error

	parsed, err = ParseRelease(f.value)
	switch {
	case err == nil:
		release = &parsed
	case errors.Is(err, ErrInvalidDate):
		r.add(BadDate, f.line, r.name(f.name)+" "+quote(f.value)+" needs a real date written YYYY-MM-DD")
	default:
		r.add(BadVersion, f.line, r.name(f.name)+" "+quote(f.value)+" must be written vX.Y.Z (YYYY-MM-DD)")
	}
	return release
}

func (r *contractReader) date(f blockField) (date Date) {
	var err error

	date, err = ParseDate(f.value)
	if err != nil {
		r.add(BadDate, f.line, r.name(f.name)+" "+quote(f.value)+" must be a real date written YYYY-MM-DD")
	}
	return date
}

func (r *contractReader) version(f blockField) (version dt.Version) {
	var err error

	version, err = ParseVersion(f.value)
	if err != nil {
		r.add(BadVersion, f.line, r.name(f.name)+" "+quote(f.value)+" must be written vX.Y.Z")
	}
	return version
}

func (r *contractReader) checkRequired() {
	var required []string
	var level string

	required = []string{StabilityField, SinceField}
	switch r.contract.Stability {
	case Deprecated:
		required = append(required, DeprecatedField, DeprecatedFromField, RemoveAfterField, UseInsteadField)
		level = " for a deprecated " + r.source.noun
	case Obsolete:
		required = append(required, UseInsteadField)
		level = " for an obsolete " + r.source.noun
	case Stable, Provisional, Experimental, Internal:
		// These need only the two fields every contract needs.
	}
	for _, name := range required {
		if r.lines[name] == 0 {
			r.add(MissingField, r.block.line, r.name(name)+" is required"+level)
		}
	}
}

func (r *contractReader) checkAllowed() {
	if r.contract.Stability == Deprecated || r.contract.Stability == "" {
		goto end
	}
	for _, name := range []string{DeprecatedField, DeprecatedFromField, RemoveAfterField, RemoveVersionField} {
		if r.lines[name] != 0 {
			r.add(FieldNotAllowed, r.lines[name], r.name(name)+" is only for deprecated "+r.source.noun+"s, and this one is "+string(r.contract.Stability))
		}
	}
end:
	return
}

func (r *contractReader) checkOrder() {
	c := r.contract
	if c.Deprecated == nil {
		goto end
	}
	if c.Since != nil && c.Deprecated.Before(*c.Since) {
		r.add(WrongOrder, r.lines[DeprecatedField], r.name(DeprecatedField)+" "+c.Deprecated.String()+" is earlier than "+r.name(SinceField)+" "+c.Since.String())
	}
	if c.RemoveAfter != "" && c.RemoveAfter.Before(c.Deprecated.Date) {
		r.add(WrongOrder, r.lines[RemoveAfterField], r.name(RemoveAfterField)+" "+string(c.RemoveAfter)+" is earlier than the "+r.name(DeprecatedField)+" date "+string(c.Deprecated.Date))
	}
	if c.RemoveVersion != "" && !versionBefore(c.Deprecated.Version, c.RemoveVersion) {
		r.add(WrongOrder, r.lines[RemoveVersionField], r.name(RemoveVersionField)+" "+string(c.RemoveVersion)+" must be later than the "+r.name(DeprecatedField)+" version "+string(c.Deprecated.Version))
	}
end:
	return
}

func (r *contractReader) checkNotice() {
	var c Contract
	var months int
	var earliest Date
	var err error

	c = r.contract
	months = c.DeprecatedFrom.NoticeMonths()
	if c.Stability != Deprecated || c.Deprecated == nil || c.RemoveAfter == "" || months == 0 {
		goto end
	}
	if c.RemoveAfter.Before(c.Deprecated.Date) {
		// checkOrder reported it.
		goto end
	}
	earliest, err = c.Deprecated.Date.AddMonths(months)
	if err != nil {
		r.add(BadDate, r.lines[DeprecatedField], err.Error())
		goto end
	}
	if c.RemoveAfter.Before(earliest) {
		r.add(NoticeTooShort, r.lines[RemoveAfterField], r.name(RemoveAfterField)+" "+string(c.RemoveAfter)+" is too soon; a "+r.source.noun+" deprecated from "+string(c.DeprecatedFrom)+" on "+string(c.Deprecated.Date)+" must stay until "+string(earliest))
	}
end:
	return
}

func (r *contractReader) add(kind ProblemKind, line int, message string) {
	r.problems = append(r.problems, Problem{Kind: kind, Line: line, Message: message})
}

// name returns the field as the contract's source spells it.
func (r *contractReader) name(field string) string {
	return r.source.fieldName(field)
}

func quote(s string) string {
	return `"` + s + `"`
}

func levelNames(levels []Level) string {
	var names []string

	for _, level := range levels {
		names = append(names, string(level))
	}
	return strings.Join(names, ", ")
}
