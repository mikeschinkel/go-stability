package gostability

import (
	"encoding/json"
	"io"
)

// writeJSON writes value indented, and without escaping characters that only
// matter inside HTML.
func writeJSON(w io.Writer, value any) (err error) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	err = enc.Encode(value)
	if err != nil {
		err = NewErr(ErrWriteOutput, err)
	}
	return err
}
