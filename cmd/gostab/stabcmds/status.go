//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// StatusArgs is what Status needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type StatusArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Require []string
	// Contract: inherit
	JSON bool
	// Contract: inherit
	Writer cliutil.Writer
}

// Status prints how far a module has got with its contracts. Problems with
// the contracts don't make it fail; that is what Lint is for.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Status(args StatusArgs) (err error) {
	var index *stability.Index
	var status stability.Status

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir})
	if err != nil {
		goto end
	}
	status, err = index.Status(stability.StatusArgs{Require: args.Require})
	if err != nil {
		goto end
	}
	if args.JSON {
		err = writeJSON(args.Writer.Writer(), status)
		goto end
	}
	printFileStatus(args.Writer, status.Files)
	printSymbolStatus(args.Writer, status.Symbols)
	if status.Contracts != nil {
		printEntryStatus(args.Writer, *status.Contracts)
	}
end:
	return err
}

func printFileStatus(w cliutil.Writer, files stability.FileStatus) {
	w.Printf("Files that export symbols: %d\n", files.Total)
	for _, version := range stability.SpecVersions() {
		printCount(w, "spec "+string(version), files.SpecVersions[version])
	}
	printCount(w, "//stability:none", files.NoContracts)
	printCount(w, "undecided", files.Undecided)
}

func printSymbolStatus(w cliutil.Writer, symbols stability.SymbolStatus) {
	w.Printf("Exported symbols: %d\n", symbols.Total)
	printLevels(w, symbols.Levels)
	printCount(w, "//stability:none", symbols.NoContracts)
	printCount(w, "no contract", symbols.Missing)
}

func printEntryStatus(w cliutil.Writer, entries stability.EntryStatus) {
	w.Printf("Contracts in %s: %d\n", stability.ContractsPath, entries.Total)
	printLevels(w, entries.Levels)
	printCount(w, "invalid", entries.Invalid)
}

func printLevels(w cliutil.Writer, levels map[stability.Level]int) {
	for _, level := range stability.Levels() {
		printCount(w, string(level), levels[level])
	}
}

func printCount(w cliutil.Writer, name string, count int) {
	w.Printf("  %-18s %d\n", name, count)
}
