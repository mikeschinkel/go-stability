package gostability

import (
	"encoding/json"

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
// warns on standard error when check would fail, because an invalid value is
// left out of the index.
func WriteIndex(args WriteIndexArgs) (err error) {
	var index *stability.Index
	var problems []stability.Problem
	var enc *json.Encoder

	index, err = stability.Load(stability.LoadArgs{Dir: args.Dir})
	if err != nil {
		goto end
	}
	problems, err = index.Check(stability.CheckArgs{})
	if err != nil {
		goto end
	}
	if len(problems) > 0 {
		args.Writer.Errorf("warning: %d contract problems; run go-stability check\n", len(problems))
	}
	enc = json.NewEncoder(args.Writer.Writer())
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(index)
	if err != nil {
		err = NewErr(ErrWriteOutput, err)
	}
end:
	return err
}
