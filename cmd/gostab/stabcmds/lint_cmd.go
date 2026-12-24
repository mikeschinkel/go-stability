//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*LintCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewLintCmd)
}

// LintCmd reports every problem with the module's contracts.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type LintCmd struct {
	// Contract: inherit
	*cliutil.CmdBase
	require []string
	json    bool
}

// NewLintCmd builds the lint command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewLintCmd() cliutil.Command {
	c := &LintCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "lint",
		Usage:       "lint [--require <packages>]... [--json]",
		Description: "Report every contract that breaks the spec, and fail if there are any",
		Order:       2,
		FlagSets: []*cliutil.FlagSet{{
			Name: "lint",
			FlagDefs: []cliutil.FlagDef{
				requireFlag(&c.require),
				{Name: "json", Usage: "Write the problems as a JSON array", Bool: &c.json},
			},
		}},
	})
	return c
}

// Handle lints the module.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *LintCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath
	var config *Config

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	config = cliutil.ConfigAs[*Config](args.Config)
	err = Lint(LintArgs{
		Dir:     dir,
		Require: requirePatterns(c.require, config),
		Config:  config,
		JSON:    c.json,
		Writer:  args.Writer,
	})
end:
	return err
}
