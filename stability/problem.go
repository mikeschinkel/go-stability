package stability

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/mikeschinkel/go-dt"
)

// ProblemKind names one way a contract can break the spec.
type ProblemKind string

// Every kind of Problem.
const (
	// MalformedContract is a line the rigid block format does not allow.
	MalformedContract ProblemKind = "malformed-contract"
	// DuplicateContract is a second Contract: block in one doc comment.
	DuplicateContract ProblemKind = "duplicate-contract"
	// UnattachedContract is a block outside an exported symbol's doc comment.
	UnattachedContract ProblemKind = "unattached-contract"
	// MissingContract is a symbol that must have a contract and has none.
	MissingContract ProblemKind = "missing-contract"
	// NothingToInherit is Contract: inherit with no contract above it.
	NothingToInherit ProblemKind = "nothing-to-inherit"
	// UnknownField is a field the spec does not define.
	UnknownField ProblemKind = "unknown-field"
	// DuplicateField is a field given twice in one block.
	DuplicateField ProblemKind = "duplicate-field"
	// MissingField is a field the contract's level requires.
	MissingField ProblemKind = "missing-field"
	// FieldNotAllowed is a field the contract's level does not take.
	FieldNotAllowed ProblemKind = "field-not-allowed"
	// TrailingComment is a // comment after a field's value.
	TrailingComment ProblemKind = "trailing-comment"
	// UnknownLevel is a value that is not a level the field accepts.
	UnknownLevel ProblemKind = "unknown-level"
	// BadVersion is a version, or a version with its date, written wrongly.
	BadVersion ProblemKind = "bad-version"
	// BadDate is a date that is written wrongly or does not exist.
	BadDate ProblemKind = "bad-date"
	// WrongOrder is a release or date earlier than one it must follow.
	WrongOrder ProblemKind = "wrong-order"
	// NoticeTooShort is a RemoveAfter date inside the notice period.
	NoticeTooShort ProblemKind = "notice-too-short"
	// MissingSpecVersion is a file with a contract and no //stability:spec line.
	MissingSpecVersion ProblemKind = "missing-spec-version"
	// BadSpecVersion is a spec version this package can't read.
	BadSpecVersion ProblemKind = "bad-spec-version"
	// BadDirective is a //stability: line that is written wrongly, repeated or
	// in the wrong place.
	BadDirective ProblemKind = "bad-directive"
	// UncontractedFile is a file that exports symbols, has no contracts, and
	// isn't marked //stability:none.
	UncontractedFile ProblemKind = "uncontracted-file"
	// UnexpectedContract is a contract in a file marked //stability:none.
	UnexpectedContract ProblemKind = "unexpected-contract"
	// MoreStableThanParent is a member whose level promises more than its
	// parent's does.
	MoreStableThanParent ProblemKind = "more-stable-than-parent"
	// MalformedFile is a contracts file that isn't valid JSON, or has a value
	// of the wrong type.
	MalformedFile ProblemKind = "malformed-file"
	// UnknownKind is a contract kind the spec does not define.
	UnknownKind ProblemKind = "unknown-kind"
	// DuplicateName is a second contract for one thing in a contracts file.
	DuplicateName ProblemKind = "duplicate-name"
	// BadValue is a name or option written wrongly in a contracts file.
	BadValue ProblemKind = "bad-value"
	// BadSchema is a format's JSON Schema that is missing or can't be read.
	BadSchema ProblemKind = "bad-schema"
	// BadDescription is a command's description file that is missing or can't
	// be read.
	BadDescription ProblemKind = "bad-description"
	// UnknownMember is a contract for something that isn't in the format's
	// schema, the command's description, or the source's text.
	UnknownMember ProblemKind = "unknown-member"
	// UnknownProtocol is a format's protocol that has no contract.
	UnknownProtocol ProblemKind = "unknown-protocol"
	// UnreadValue is a warning about text, or an environment variable's name,
	// that is built at run time.
	UnreadValue ProblemKind = "unread-value"
	// RemovalDue is a warning about something deprecated that is still there
	// after its RemoveAfter date.
	RemovalDue ProblemKind = "removal-due"

	// RemovedWithoutNotice is something removed that was never deprecated.
	RemovedWithoutNotice ProblemKind = "removed-without-notice"
	// RemovedTooSoon is something removed before its notice ended.
	RemovedTooSoon ProblemKind = "removed-too-soon"
	// ReleaseTooSmall is a change that needs a larger version bump.
	ReleaseTooSmall ProblemKind = "release-too-small"
	// PromiseLowered is a contract that promises less than it did.
	PromiseLowered ProblemKind = "promise-lowered"
	// NoticeChanged is a deprecation that doesn't match the earlier release.
	NoticeChanged ProblemKind = "notice-changed"
	// ProtocolBroken is a breaking change to a format in a protocol that
	// promises not to have one.
	ProtocolBroken ProblemKind = "protocol-broken"

	// MissingEntry is a change that the changelog doesn't name.
	MissingEntry ProblemKind = "missing-entry"
	// WrongHeading is a changelog heading that doesn't suit the release.
	WrongHeading ProblemKind = "wrong-heading"
)

// ProblemKinds returns every kind of problem.
func ProblemKinds() []ProblemKind {
	return []ProblemKind{
		MalformedContract, DuplicateContract, UnattachedContract, MissingContract,
		NothingToInherit, UnknownField, DuplicateField, MissingField,
		FieldNotAllowed, TrailingComment, UnknownLevel, BadVersion, BadDate,
		WrongOrder, NoticeTooShort, MissingSpecVersion, BadSpecVersion,
		BadDirective, UncontractedFile, UnexpectedContract, MoreStableThanParent,
		MalformedFile, UnknownKind, DuplicateName, BadValue, BadSchema,
		BadDescription,
		UnknownMember, UnknownProtocol, UnreadValue, RemovalDue,
		RemovedWithoutNotice, RemovedTooSoon, ReleaseTooSmall, PromiseLowered,
		NoticeChanged, ProtocolBroken, MissingEntry, WrongHeading,
	}
}

// Problem is one broken rule and where it is.
type Problem struct {
	Kind    ProblemKind    `json:"kind"`
	File    dt.RelFilepath `json:"file"`
	Line    int            `json:"line"`
	Symbol  string         `json:"symbol,omitempty"`
	Message string         `json:"message"`
	// Warning means the problem doesn't break the spec, so lint doesn't fail.
	Warning bool `json:"warning,omitempty"`
}

// String returns the problem as file:line: symbol: message (kind).
func (p Problem) String() string {
	return p.position() + " (" + string(p.Kind) + ")"
}

func (p Problem) position() string {
	var sb strings.Builder

	sb.WriteString(string(p.File))
	if p.Line > 0 {
		// Something removed has no line.
		sb.WriteString(":")
		sb.WriteString(strconv.Itoa(p.Line))
	}
	sb.WriteString(": ")
	if p.Warning {
		sb.WriteString("warning: ")
	}
	if p.Symbol != "" {
		sb.WriteString(p.Symbol)
		sb.WriteString(": ")
	}
	sb.WriteString(p.Message)
	return sb.String()
}

func sortProblems(problems []Problem) {
	slices.SortStableFunc(problems, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
}
