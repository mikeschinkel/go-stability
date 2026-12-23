package gostability

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*IndexCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewIndexCmd)
}

// IndexCmd writes the module's contract index.
type IndexCmd struct {
	*cliutil.CmdBase
}

// NewIndexCmd builds the index command.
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
