package stability

import (
	"slices"

	"github.com/mikeschinkel/go-dt"
)

// DraftArgs holds the options for Draft.
type DraftArgs struct {
	// Require lists the packages to draft contracts in, in the form
	// LintArgs.Require takes.
	Require []string
	// Cover lists the kinds beyond Go symbols to draft contracts for.
	Cover []ContractKind
	// Since is the release that every drafted contract names.
	Since Release
}

// Draft is the contracts a module lacks, written into its files' text. Nothing
// is saved.
type Draft struct {
	Files []DraftFile
	// Skipped lists what Draft leaves for a person to do.
	Skipped []DraftSkip
}

// DraftFile is a file with contracts added.
type DraftFile struct {
	Path    dt.RelFilepath
	Content []byte
	// Contracts is how many contracts were added, those that inherit included.
	Contracts int
}

// DraftSkip is something Draft can't write a contract for.
type DraftSkip struct {
	File    dt.RelFilepath
	Line    int
	Symbol  string
	Message string
}

// String returns the skip as file:line: symbol: message.
func (s DraftSkip) String() string {
	return Problem{File: s.File, Line: s.Line, Symbol: s.Symbol, Message: s.Message}.position()
}

// Draft writes an experimental contract for everything Lint would report as
// having none. A member inherits from its parent. An experimental contract
// promises nothing, so a person still has to decide what to promise.
func (x *Index) Draft(args DraftArgs) (draft Draft, err error) {
	var packages []Package
	var file DraftFile
	var skipped []DraftSkip

	err = validateCover(args.Cover)
	if err != nil {
		goto end
	}
	err = x.checkDraftable()
	if err != nil {
		goto end
	}
	packages, err = x.match(args.Require)
	if err != nil {
		goto end
	}
	for _, pkg := range packages {
		for _, f := range pkg.Files {
			if f.NoContracts || len(pkg.fileSymbols(f.Path)) == 0 {
				continue
			}
			file, skipped = draftSource(x.sources[f.Path], f, pkg.internalTypes(), args.Since)
			draft.add(file)
			draft.Skipped = append(draft.Skipped, skipped...)
		}
	}
	file, err = x.draftContracts(args)
	if err != nil {
		goto end
	}
	draft.add(file)
end:
	return draft, err
}

func (d *Draft) add(file DraftFile) {
	if file.Contracts > 0 {
		d.Files = append(d.Files, file)
	}
}

// checkDraftable reports a contracts file that can't be added to.
func (x *Index) checkDraftable() (err error) {
	for _, problem := range x.problems {
		if problem.File == ContractsPath && problem.Kind == MalformedFile {
			err = NewErr(ErrDraft, "file", ContractsPath, "line", problem.Line, "reason", problem.Message)
			goto end
		}
	}
end:
	return err
}

// internalTypes names the package's types whose methods can't be more than
// internal.
func (p Package) internalTypes() (names []string) {
	for _, sym := range p.Symbols {
		if sym.Kind == TypeSymbol && sym.Contract != nil && sym.Contract.Stability == Internal {
			names = append(names, sym.Name)
		}
	}
	return slices.Compact(names)
}
