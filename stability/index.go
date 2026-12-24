//stability:spec v0.1

package stability

import (
	"github.com/mikeschinkel/go-dt"
)

// IndexVersion is the version of the JSON an Index is written as.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const IndexVersion = 1

// SymbolKind says what a Symbol is.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type SymbolKind string

// The kinds of Symbol.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
const (
	// Contract: inherit
	ConstSymbol SymbolKind = "const"
	// Contract: inherit
	VarSymbol SymbolKind = "var"
	// Contract: inherit
	TypeSymbol SymbolKind = "type"
	// Contract: inherit
	FuncSymbol SymbolKind = "func"
	// Contract: inherit
	MethodSymbol SymbolKind = "method"
	// FieldSymbol is a struct field.
	//
	// Contract: inherit
	FieldSymbol SymbolKind = "field"
	// InterfaceMethodSymbol is a method an interface lists.
	//
	// Contract: inherit
	InterfaceMethodSymbol SymbolKind = "interface-method"
)

// Index is every exported symbol in a module and its contract.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Index struct {
	// Contract: inherit
	Version int `json:"version"`
	// Contract: inherit
	Module string `json:"module"`
	// Contract: inherit
	Packages []Package `json:"packages"`
	// Contracts is nil when the module has no contracts file.
	//
	// Contract: inherit
	Contracts *ContractsFile `json:"contracts,omitempty"`

	problems []Problem
	calls    []sourceCall
	sources  map[dt.RelFilepath]source
	missing  []missingEntry
	root     jsonNode // The contracts file.
	// schemas holds each format's JSON Schema, and described each program's
	// command description, by name.
	schemas   map[string]jsonNode
	described map[string]jsonNode
}

// Package is one package of the module.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Package struct {
	// Contract: inherit
	ImportPath string `json:"import_path"`
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Dir dt.PathSegments `json:"dir"`
	// Contract: inherit
	Files []File `json:"files"`
	// Contract: inherit
	Symbols []Symbol `json:"symbols"`
}

// File is one source file of a package.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type File struct {
	// Contract: inherit
	Path dt.RelFilepath `json:"path"`
	// SpecVersion is the version of the spec the file's contracts follow. It
	// is empty when the file doesn't state one this package can read.
	//
	// Contract: inherit
	SpecVersion SpecVersion `json:"spec_version,omitempty"`
	// NoContracts means the file is marked //stability:none.
	//
	// Contract: inherit
	NoContracts bool `json:"no_contracts,omitempty"`
	// Reason is what follows //stability:none, if anything does.
	//
	// Contract: inherit
	Reason string `json:"reason,omitempty"`

	contractLine int // Line of the first contract, or 0.
}

// Symbol is one exported symbol.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Symbol struct {
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Kind SymbolKind `json:"kind"`
	// Contract: inherit
	Parent string `json:"parent,omitempty"`
	// Contract: inherit
	File dt.RelFilepath `json:"file"`
	// Contract: inherit
	Line int `json:"line"`
	// Inherited means the contract is the parent's or the group's, taken by
	// writing Contract: inherit.
	//
	// Contract: inherit
	Inherited bool `json:"inherited,omitempty"`
	// Contract is nil when the symbol has none.
	//
	// Contract: inherit
	Contract *Contract `json:"contract"`

	// reported means a problem already covers the symbol's lack of a contract.
	reported bool
}
