//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

// WriteIndexArgs is what WriteIndex needs.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type WriteIndexArgs struct {
	// Contract: inherit
	Dir dt.DirPath
	// Contract: inherit
	Writer cliutil.Writer
}

// WriteIndex writes a module's contract index to standard output as JSON. It
// warns on standard error when lint would fail, because an invalid value is
// left out of the index.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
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
		args.Writer.Errorf("warning: %d contract problems; run gostab lint\n", len(problems))
	}
	err = writeJSON(args.Writer.Writer(), index)
end:
	return err
}
