package gostability

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// LintArgs is what Lint needs.
type LintArgs struct {
	Dir     dt.DirPath
	Require []string
	JSON    bool
	Writer  cliutil.Writer
}

// Lint prints every problem with a module's contracts and returns
// ErrProblemsFound if there are any. Problems print even with --quiet.
func Lint(args LintArgs) (err error) {
	var index *stability.Index
	var problems []stability.Problem

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir})
	if err != nil {
		goto end
	}
	problems, err = index.Lint(stability.LintArgs{Require: args.Require})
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
	if len(problems) > 0 {
		err = NewErr(ErrProblemsFound, "count", len(problems))
		goto end
	}
	if !args.JSON {
		args.Writer.Printf("ok: no contract problems\n")
	}
end:
	return err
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
