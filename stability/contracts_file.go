package stability

import (
	"github.com/mikeschinkel/go-dt"
)

// ContractsPath is where a module keeps its contracts for things that are not
// Go symbols, relative to the module's root.
const ContractsPath = dt.RelFilepath(".go-stability/contracts.json")

// ContractKind says what sort of thing a contract in a contracts file covers.
type ContractKind string

// The kinds of contract a contracts file can hold.
const (
	// TextContract covers error messages and command output.
	TextContract ContractKind = "text"
	// FormatContract covers JSON messages, config files and data files.
	FormatContract ContractKind = "format"
	// CommandContract covers a command's arguments, flags and exit codes.
	CommandContract ContractKind = "command"
	// ProtocolContract covers one version of the rules two programs follow to
	// talk to each other.
	ProtocolContract ContractKind = "protocol"
	// EnvContract covers an environment variable.
	EnvContract ContractKind = "env"
)

// ContractKinds returns every kind in the order the spec lists them.
func ContractKinds() []ContractKind {
	return []ContractKind{TextContract, FormatContract, CommandContract, ProtocolContract, EnvContract}
}

// hasMembers reports whether a contract of this kind can have members.
func (k ContractKind) hasMembers() bool {
	return k == TextContract || k == FormatContract || k == CommandContract
}

// Direction says which side of a format the module is on, which decides what
// change breaks it.
type Direction string

// The directions of a format.
const (
	// Written means the module writes it and others read it.
	Written Direction = "written"
	// Read means others write it and the module reads it.
	Read Direction = "read"
	// Both means the module writes and reads it, as with a data file.
	Both Direction = "both"
)

// ContractsFile is what a module's contracts file holds.
type ContractsFile struct {
	Path dt.RelFilepath `json:"path"`
	// SpecVersion is empty when the file doesn't state one this package can
	// read.
	SpecVersion SpecVersion `json:"spec_version,omitempty"`
	Entries     []Entry     `json:"entries"`
}

// Entry is one contract in a contracts file, or one member of it.
type Entry struct {
	Kind ContractKind `json:"kind"`
	Name string       `json:"name"`
	// Member is the part of the thing this covers, such as a format's field.
	// It is empty for the contract on the whole thing.
	Member string `json:"member,omitempty"`
	Line   int    `json:"line"`
	// Schema is a format's JSON Schema file, relative to the module's root.
	Schema    dt.RelFilepath `json:"schema,omitempty"`
	Direction Direction      `json:"direction,omitempty"`
	// Protocols names the protocols a format is part of.
	Protocols []string `json:"protocols,omitempty"`
	// Description is the file that describes a command.
	Description dt.RelFilepath `json:"description,omitempty"`
	// Inherited means the contract is the parent's, taken by writing
	// "inherit".
	Inherited bool `json:"inherited,omitempty"`
	// Contract is nil when the entry has no valid one.
	Contract *Contract `json:"contract"`
}

// String names the entry in a problem.
func (e Entry) String() (name string) {
	name = string(e.Kind) + " " + e.Name
	if e.Member != "" {
		name += " " + e.Member
	}
	return name
}
