//stability:spec v0.1

package stabcmds

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// LintArgs is what Lint needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type LintArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Require []string
	// Contract: inherit
	Config *Config
	// Contract: inherit
	JSON bool
	// Contract: inherit
	Writer cliutil.Writer
}

// Lint prints every problem with a module's contracts and returns
// ErrProblemsFound if any is more than a warning. Problems print even with --quiet.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func Lint(args LintArgs) (err error) {
	var index *stability.Index
	var problems []stability.Problem
	var errorCount int

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir, TextFunctions: args.Config.TextFunctions})
	if err != nil {
		goto end
	}
	problems, err = index.Lint(stability.LintArgs{
		Require: args.Require,
		Cover:   args.Config.Cover,
		Today:   today(),
	})
	if err != nil {
		goto end
	}
	for i := range problems {
		problems[i].File = dt.RelFilepath(filepath.Join(string(args.Dir), string(problems[i].File)))
	}
	if args.JSON {
		err = writeJSON(args.Writer.Writer(), append([]stability.Problem{}, problems...))
	} else {
		err = printProblems(args.Writer.Writer(), problems)
	}
	if err != nil {
		goto end
	}
	errorCount = stability.CountErrors(problems)
	if errorCount > 0 {
		err = NewErr(ErrProblemsFound, "count", errorCount)
		goto end
	}
	if !args.JSON {
		args.Writer.Printf("ok: no contract problems\n")
	}
end:
	return err
}

// today returns the date in UTC, so that lint gives the same answer in every
// time zone.
func today() stability.Date {
	return stability.Date(time.Now().UTC().Format(time.DateOnly))
}

func printProblems(w io.Writer, problems []stability.Problem) (err error) {
	for _, problem := range problems {
		_, err = fmt.Fprintln(w, problem.String())
		if err != nil {
			err = NewErr(ErrWriteOutput, err)
			goto end
		}
	}
end:
	return err
}
