package gostability

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// WriteIndexArgs is what WriteIndex needs.
type WriteIndexArgs struct {
	Dir    dt.DirPath
	Writer cliutil.Writer
}

// WriteIndex writes a module's contract index to standard output as JSON. It
// warns on standard error when lint would fail, because an invalid value is
// left out of the index.
func WriteIndex(args WriteIndexArgs) (err error) {
	var index *stability.Index
	var problems []stability.Problem

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir})
	if err != nil {
		goto end
	}
	problems, err = index.Lint(stability.LintArgs{})
	if err != nil {
		goto end
	}
	if len(problems) > 0 {
		args.Writer.Errorf("warning: %d contract problems; run go-stability lint\n", len(problems))
	}
	err = writeJSON(args.Writer.Writer(), index)
end:
	return err
}
