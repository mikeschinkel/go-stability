//stability:spec v0.1

package stability

import (
	"github.com/mikeschinkel/go-dt"
)

// ContractsPath is where a module keeps its contracts for things that are not
// Go symbols, relative to the module's root.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const ContractsPath = dt.RelFilepath(".go-stability/contracts.json")

// ContractKind says what sort of thing a contract in a contracts file covers.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ContractKind string

// The kinds of contract a contracts file can hold.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// TextContract covers error messages and command output.
	//
	// Contract: inherit
	TextContract ContractKind = "text"
	// FormatContract covers JSON messages, config files and data files.
	//
	// Contract: inherit
	FormatContract ContractKind = "format"
	// CommandContract covers a command's arguments, flags and exit codes.
	//
	// Contract: inherit
	CommandContract ContractKind = "command"
	// ProtocolContract covers one version of the rules two programs follow to
	// talk to each other.
	//
	// Contract: inherit
	ProtocolContract ContractKind = "protocol"
	// EnvContract covers an environment variable.
	//
	// Contract: inherit
	EnvContract ContractKind = "env"
)

// ContractKinds returns every kind in the order the spec lists them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func ContractKinds() []ContractKind {
	return []ContractKind{TextContract, FormatContract, CommandContract, ProtocolContract, EnvContract}
}

// hasMembers reports whether a contract of this kind can have members.
func (k ContractKind) hasMembers() bool {
	return k == TextContract || k == FormatContract || k == CommandContract
}

// Direction says which side of a format the module is on, which decides what
// change breaks it.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Direction string

// The directions of a format.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Written means the module writes it and others read it.
	//
	// Contract: inherit
	Written Direction = "written"
	// Read means others write it and the module reads it.
	//
	// Contract: inherit
	Read Direction = "read"
	// Both means the module writes and reads it, as with a data file.
	//
	// Contract: inherit
	Both Direction = "both"
)

// ContractsFile is what a module's contracts file holds.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ContractsFile struct {
	// Contract: inherit
	Path dt.RelFilepath `json:"path"`
	// SpecVersion is empty when the file doesn't state one this package can
	// read.
	//
	// Contract: inherit
	SpecVersion SpecVersion `json:"spec_version,omitempty"`
	// Contract: inherit
	Entries []Entry `json:"entries"`
}

// Entry is one contract in a contracts file, or one member of it.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Entry struct {
	// Contract: inherit
	Kind ContractKind `json:"kind"`
	// Contract: inherit
	Name string `json:"name"`
	// Member is the part of the thing this covers, such as a format's field.
	// It is empty for the contract on the whole thing.
	//
	// Contract: inherit
	Member string `json:"member,omitempty"`
	// Contract: inherit
	Line int `json:"line"`
	// Schema is a format's JSON Schema file, relative to the module's root.
	//
	// Contract: inherit
	Schema dt.RelFilepath `json:"schema,omitempty"`
	// Contract: inherit
	Direction Direction `json:"direction,omitempty"`
	// Protocols names the protocols a format is part of.
	//
	// Contract: inherit
	Protocols []string `json:"protocols,omitempty"`
	// Description is the file that describes a command.
	//
	// Contract: inherit
	Description dt.RelFilepath `json:"description,omitempty"`
	// Inherited means the contract is the parent's, taken by writing
	// "inherit".
	//
	// Contract: inherit
	Inherited bool `json:"inherited,omitempty"`
	// Contract is nil when the entry has no valid one.
	//
	// Contract: inherit
	Contract *Contract `json:"contract"`
}

// String names the entry in a problem.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (e Entry) String() (name string) {
	name = string(e.Kind) + " " + e.Name
	if e.Member != "" {
		name += " " + e.Member
	}
	return name
}
