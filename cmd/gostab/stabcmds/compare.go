package stabcmds

import (
	"path/filepath"
	"strings"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// CompareArgs is what Compare needs.
type CompareArgs struct {
	Dir     dt.DirPath
	Config  *Config
	From    string // The earlier version, or empty for the latest release.
	Release string // The version to be released, if it is known.
	JSON    bool
	Writer  cliutil.Writer
}

// Compare prints every change since an earlier release that breaks one of its
// contracts, and returns ErrProblemsFound if there are any.
func Compare(args CompareArgs) (err error) {
	var from, to dt.Version
	var result stability.Comparison

	from, err = parseVersionFlag("from", args.From)
	if err != nil {
		goto end
	}
	to, err = parseVersionFlag("release", args.Release)
	if err != nil {
		goto end
	}
	result, err = stability.Compare(stability.CompareArgs{
		Dir:           args.Dir,
		From:          from,
		To:            to,
		Today:         today(),
		TextFunctions: args.Config.TextFunctions,
	})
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
