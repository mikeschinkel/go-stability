package gostability

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// CheckArgs is what Check needs.
type CheckArgs struct {
	Dir     dt.DirPath
	Require []string
	Writer  cliutil.Writer
}

// Check prints every problem with a module's contracts, one per line, and
// returns ErrProblemsFound if there are any. Problems print even with --quiet.
func Check(args CheckArgs) (err error) {
	var index *stability.Index
	var problems []stability.Problem
	var total, contracted int

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir})
	if err != nil {
		goto end
	}
	problems, err = index.Check(stability.CheckArgs{Require: args.Require})
	if err != nil {
		goto end
	}
	err = printProblems(args.Writer.Writer(), args.Dir, problems)
	if err != nil {
		goto end
	}
	if len(problems) > 0 {
		err = NewErr(ErrProblemsFound, "count", len(problems))
		goto end
	}
	total, contracted = index.SymbolCount()
	args.Writer.Printf("ok: %d of %d exported symbols have a contract\n", contracted, total)
	printSpecCounts(args.Writer, index.SpecFileCounts())
end:
	return err
}

func printSpecCounts(w cliutil.Writer, counts map[stability.SpecVersion]int) {
	for _, version := range stability.SpecVersions() {
		if counts[version] > 0 {
			w.Printf("files on spec %s: %d\n", version, counts[version])
		}
	}
}

func printProblems(w io.Writer, dir dt.DirPath, problems []stability.Problem) (err error) {
	for _, problem := range problems {
		problem.File = dt.RelFilepath(filepath.Join(string(dir), string(problem.File)))
		_, err = fmt.Fprintln(w, problem.String())
		if err != nil {
			err = NewErr(ErrWriteOutput, err)
			goto end
		}
	}
end:
	return err
}
