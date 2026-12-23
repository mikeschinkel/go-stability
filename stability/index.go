package stability

import (
	"slices"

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

	problems []Problem
}

// Package is one package of the module.
type Package struct {
	ImportPath string          `json:"import_path"`
	Name       string          `json:"name"`
	Dir        dt.PathSegments `json:"dir"`
	Symbols    []Symbol        `json:"symbols"`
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
	// Spec is the spec version the symbol's file states. It is empty when the
	// symbol has no contract.
	Spec SpecVersion `json:"spec,omitempty"`
	// Contract is nil when the symbol has none.
	Contract *Contract `json:"contract"`

	// reported means a problem already covers the symbol's lack of a contract.
	reported bool
}

// CheckArgs holds the options for Check.
type CheckArgs struct {
	// Require lists the packages whose every exported symbol must have a
	// contract, as patterns relative to the module root such as "./..." or
	// "./extension", or as import paths. A "..." pattern leaves out main
	// packages and internal directories, which other modules can't import.
	Require []string
}

// Check returns every problem with the module's contracts, by file and line.
func (x *Index) Check(args CheckArgs) (problems []Problem, err error) {
	var required []Package

	problems = slices.Clone(x.problems)
	required, err = x.match(args.Require)
	if err != nil {
		goto end
	}
	for _, pkg := range required {
		problems = append(problems, pkg.missing()...)
	}
	sortProblems(problems)
end:
	return problems, err
}

// SymbolCount returns how many symbols the index holds and how many of them
// have a contract.
func (x *Index) SymbolCount() (total, contracted int) {
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			total++
			if sym.Contract != nil {
				contracted++
			}
		}
	}
	return total, contracted
}

// SpecFileCounts returns how many files with a contract follow each version of
// the spec, so that an upgrade made a few files at a time can be followed.
func (x *Index) SpecFileCounts() (counts map[SpecVersion]int) {
	seen := map[dt.RelFilepath]bool{}
	counts = map[SpecVersion]int{}
	for _, pkg := range x.Packages {
		for _, sym := range pkg.Symbols {
			if sym.Spec == "" || seen[sym.File] {
				continue
			}
			seen[sym.File] = true
			counts[sym.Spec]++
		}
	}
	return counts
}

func (p Package) missing() (problems []Problem) {
	for _, sym := range p.Symbols {
		if sym.Contract != nil || sym.reported {
			continue
		}
		problems = append(problems, Problem{
			Kind:    MissingContract,
			File:    sym.File,
			Line:    sym.Line,
			Symbol:  sym.Name,
			Message: "exported " + string(sym.Kind) + " has no contract",
		})
	}
	return problems
}
