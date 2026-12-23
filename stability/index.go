package stability

import (
	"github.com/mikeschinkel/go-dt"
)

// IndexVersion is the version of the JSON an Index is written as.
const IndexVersion = 1

// SymbolKind says what a Symbol is.
type SymbolKind string

// The kinds of Symbol.
const (
	ConstSymbol  SymbolKind = "const"
	VarSymbol    SymbolKind = "var"
	TypeSymbol   SymbolKind = "type"
	FuncSymbol   SymbolKind = "func"
	MethodSymbol SymbolKind = "method"
	// FieldSymbol is a struct field.
	FieldSymbol SymbolKind = "field"
	// InterfaceMethodSymbol is a method an interface lists.
	InterfaceMethodSymbol SymbolKind = "interface-method"
)

// Index is every exported symbol in a module and its contract.
type Index struct {
	Version  int       `json:"version"`
	Module   string    `json:"module"`
	Packages []Package `json:"packages"`
	// Contracts is nil when the module has no contracts file.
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
type Package struct {
	ImportPath string          `json:"import_path"`
	Name       string          `json:"name"`
	Dir        dt.PathSegments `json:"dir"`
	Files      []File          `json:"files"`
	Symbols    []Symbol        `json:"symbols"`
}

// File is one source file of a package.
type File struct {
	Path dt.RelFilepath `json:"path"`
	// SpecVersion is the version of the spec the file's contracts follow. It
	// is empty when the file doesn't state one this package can read.
	SpecVersion SpecVersion `json:"spec_version,omitempty"`
	// NoContracts means the file is marked //stability:none.
	NoContracts bool `json:"no_contracts,omitempty"`
	// Reason is what follows //stability:none, if anything does.
	Reason string `json:"reason,omitempty"`

	contractLine int // Line of the first contract, or 0.
}

// Symbol is one exported symbol.
type Symbol struct {
	Name   string         `json:"name"`
	Kind   SymbolKind     `json:"kind"`
	Parent string         `json:"parent,omitempty"`
	File   dt.RelFilepath `json:"file"`
	Line   int            `json:"line"`
	// Inherited means the contract is the parent's or the group's, taken by
	// writing Contract: inherit.
	Inherited bool `json:"inherited,omitempty"`
	// Contract is nil when the symbol has none.
	Contract *Contract `json:"contract"`

	// reported means a problem already covers the symbol's lack of a contract.
	reported bool
}
