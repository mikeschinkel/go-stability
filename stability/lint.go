//stability:spec v0.1

package stability

import (
	"slices"
	"strconv"

	"github.com/mikeschinkel/go-dt"
)

// LintArgs holds the options for Lint.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type LintArgs struct {
	// Require lists the packages whose every exported symbol must have a
	// contract, as patterns relative to the module root such as "./..." or
	// "./extension", or as import paths. A "..." pattern leaves out main
	// packages and internal directories, which other modules can't import.
	// With no patterns, Lint requires contracts in every importable package.
	//
	// Contract: inherit
	Require []string
	// Cover lists the kinds whose every use in the source must have a contract
	// in the contracts file. Lint can look for text and env. It can't look for
	// the other kinds, so for them it only needs the file to have a contract.
	//
	// Contract: inherit
	Cover []ContractKind
	// Today turns on warnings about removals that are due. With no date there
	// are none.
	//
	// Contract: inherit
	Today Date
}

// Lint returns every problem with the module's contracts, by file and line.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (x *Index) Lint(args LintArgs) (problems []Problem, err error) {
	var required []Package

	err = validateCover(args.Cover)
	if err != nil {
		goto end
	}
	problems = slices.Clone(x.problems)
	required, err = x.match(args.Require)
	if err != nil {
		goto end
	}
	for _, pkg := range required {
		problems = append(problems, pkg.missing()...)
	}
	problems = append(problems, x.checkCovered(args.Cover)...)
	problems = append(problems, x.removalsDue(args.Today)...)
	sortProblems(problems)
end:
	return problems, err
}

// missing reports each file that has no contracts, and each symbol without one
// in the other files.
func (p Package) missing() (problems []Problem) {
	var symbols []Symbol

	for _, file := range p.Files {
		symbols = p.fileSymbols(file.Path)
		switch {
		case file.NoContracts || len(symbols) == 0:
			continue
		case file.contractLine == 0:
			problems = append(problems, uncontractedFile(file, symbols))
		default:
			problems = append(problems, missingContracts(symbols)...)
		}
	}
	return problems
}

func (p Package) fileSymbols(path dt.RelFilepath) (symbols []Symbol) {
	for _, sym := range p.Symbols {
		if sym.File == path {
			symbols = append(symbols, sym)
		}
	}
	return symbols
}

func uncontractedFile(file File, symbols []Symbol) Problem {
	noun := " symbols"
	if len(symbols) == 1 {
		noun = " symbol"
	}
	return Problem{
		Kind: UncontractedFile,
		File: file.Path,
		Line: symbols[0].Line,
		Message: "file exports " + strconv.Itoa(len(symbols)) + noun +
			" and has no contracts; add them, or put //stability:none above its package line",
	}
}

func missingContracts(symbols []Symbol) (problems []Problem) {
	for _, sym := range symbols {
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
