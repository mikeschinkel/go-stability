package gostability

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*CheckCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewCheckCmd)
}

// CheckCmd reports every problem with the module's contracts.
type CheckCmd struct {
	*cliutil.CmdBase
	require []string
}

// NewCheckCmd builds the check command.
func NewCheckCmd() cliutil.Command {
	c := &CheckCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "check",
		Usage:       "check [--require <packages>]...",
		Description: "Report every contract that breaks the spec, and fail if there are any",
		Order:       2,
		FlagSets: []*cliutil.FlagSet{{
			Name: "check",
			FlagDefs: []cliutil.FlagDef{
				{Name: "require", Usage: "Packages whose every exported symbol must have a contract, such as ./... (repeatable; replaces the config file's list)", Strings: &c.require, Split: true, Example: "./..."},
			},
		}},
	})
	return c
}

// Handle checks the module.
func (c *CheckCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	err = Check(CheckArgs{
		Dir:     dir,
		Require: requirePatterns(c.require, cliutil.ConfigAs[*Config](args.Config)),
		Writer:  args.Writer,
	})
end:
	return err
}

// requirePatterns returns the flag's patterns, or the config's without any.
func requirePatterns(flag []string, config *Config) (patterns []string) {
	patterns = flag
	if len(patterns) == 0 {
		patterns = config.Require
	}
	return patterns
}
