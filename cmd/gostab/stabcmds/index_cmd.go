//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*IndexCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewIndexCmd)
}

// IndexCmd writes the module's contract index.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type IndexCmd struct {
	// Contract: inherit
	*cliutil.CmdBase
}

// NewIndexCmd builds the index command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewIndexCmd() cliutil.Command {
	return &IndexCmd{
		CmdBase: cliutil.NewCmdBase(cliutil.CmdArgs{
			Name:        "index",
			Usage:       "index",
			Description: "Write every exported symbol and its contract to standard output as JSON",
			Order:       1,
		}),
	}
}

// Handle writes the index.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *IndexCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	err = WriteIndex(WriteIndexArgs{Dir: dir, Writer: args.Writer})
end:
	return err
}
