//stability:spec v0.1

package stabcmds

import (
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// CompareArgs is what Compare needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type CompareArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Config *Config
	// Contract: inherit
	From string // The earlier version, or empty for the latest release.
	// Contract: inherit
	Release string // The version to be released, if it is known.
	// Contract: inherit
	JSON bool
	// Contract: inherit
	Writer cliutil.Writer
}

// Compare prints every change since an earlier release that breaks one of its
// contracts, and returns ErrProblemsFound if there are any.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Compare(args CompareArgs) (err error) {
	var result stability.Comparison

	result, err = compareReleases(args.Dir, args.Config, args.From, args.Release)
	if err != nil {
		goto end
	}
	for i := range result.Problems {
		result.Problems[i].File = dt.RelFilepath(filepath.Join(string(args.Dir), string(result.Problems[i].File)))
	}
	for i := range result.Changes {
		result.Changes[i].File = dt.RelFilepath(filepath.Join(string(args.Dir), string(result.Changes[i].File)))
	}
	if args.JSON {
		err = writeJSON(args.Writer.Writer(), result)
	} else {
		err = printProblems(args.Writer.Writer(), result.Problems)
	}
	if err != nil {
		goto end
	}
	if !args.JSON {
		printComparison(args.Writer, result)
	}
	if len(result.Problems) > 0 {
		err = NewErr(ErrProblemsFound, "count", len(result.Problems))
	}
end:
	return err
}

// compareReleases compares the module with an earlier release. The versions
// are as the command line gives them.
func compareReleases(dir dt.DirPath, config *Config, from, release string) (result stability.Comparison, err error) {
	var earlier, to dt.Version

	earlier, err = parseVersionFlag("from", from)
	if err != nil {
		goto end
	}
	to, err = parseVersionFlag("release", release)
	if err != nil {
		goto end
	}
	result, err = stability.Compare(stability.CompareArgs{
		Dir:           dir,
		From:          earlier,
		To:            to,
		Today:         today(),
		TextFunctions: config.TextFunctions,
	})
end:
	return result, err
}

func parseVersionFlag(name, value string) (version dt.Version, err error) {
	if value == "" {
		goto end
	}
	version, err = stability.ParseVersion(value)
	if err != nil {
		err = NewErr(ErrInvalidVersionFlag, "flag", "--"+name, err)
	}
end:
	return version, err
}

func printComparison(w cliutil.Writer, result stability.Comparison) {
	var needs string

	if result.From == nil {
		w.Printf("ok: there is no earlier release to compare with\n")
		goto end
	}
	needs = "nothing with a contract changed"
	if len(result.Changes) > 0 {
		needs = counted(len(result.Changes), "change")
	}
	if result.Needs != "" {
		needs = strings.Join([]string{needs, ", which ", need(len(result.Changes)), " at least a ", string(result.Needs), " release"}, "")
	}
	w.Printf("compared with %s, which has %s: %s\n", result.From.Version, counted(result.Contracts, "contract"), needs)
end:
	return
}

func need(count int) (verb string) {
	verb = "need"
	if count == 1 {
		verb = "needs"
	}
	return verb
}
