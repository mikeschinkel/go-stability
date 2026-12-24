//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

const dirFlagName = "dir"

var _ cliutil.Options = (*Options)(nil)

// Options are the global flags.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Options struct {
	// Contract: inherit
	*cliutil.GlobalOptions
	dir string
}

// NewOptions builds a fresh Options value for each run.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewOptions() cliutil.Options {
	return &Options{
		GlobalOptions: cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{
			Omit: []string{cliutil.TimeoutFlagName, cliutil.DryRunFlagName, cliutil.ForceFlagName},
		}),
	}
}

// FlagDefs declares the app's own global flags.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (o *Options) FlagDefs() []cliutil.FlagDef {
	return []cliutil.FlagDef{
		{Name: dirFlagName, Shortcut: 'd', Usage: "Root directory of the Go module to read", DefaultString: ".", String: &o.dir},
	}
}

// Dir returns the module's root as the user gave it, so that file names in
// the output are relative to where the user is.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (o *Options) Dir() (dir dt.DirPath, err error) {
	return moduleDir(o.dir)
}

func moduleDir(s string) (dir dt.DirPath, err error) {
	dir, err = dt.ParseDirPath(s)
	if err != nil {
		err = NewErr(ErrInvalidDir, "dir", s, err)
	}
	return dir, err
}
