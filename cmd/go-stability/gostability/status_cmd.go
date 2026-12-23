package gostability

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*StatusCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewStatusCmd)
}

// StatusCmd counts the module's contracts.
type StatusCmd struct {
	*cliutil.CmdBase
	require []string
	json    bool
}

// NewStatusCmd builds the status command.
func NewStatusCmd() cliutil.Command {
	c := &StatusCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "status",
		Usage:       "status [--require <packages>]... [--json]",
		Description: "Count the files on each spec version and the symbols at each level",
		Order:       3,
		FlagSets: []*cliutil.FlagSet{{
			Name: "status",
			FlagDefs: []cliutil.FlagDef{
				requireFlag(&c.require),
				{Name: "json", Usage: "Write the counts as JSON", Bool: &c.json},
			},
		}},
	})
	return c
}

// Handle counts them.
func (c *StatusCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	err = Status(StatusArgs{
		Dir:     dir,
		Require: requirePatterns(c.require, cliutil.ConfigAs[*Config](args.Config)),
		JSON:    c.json,
		Writer:  args.Writer,
	})
end:
	return err
}
