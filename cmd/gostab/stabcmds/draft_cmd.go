//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*DraftCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewDraftCmd)
}

// DraftCmd writes the first contracts of a module.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type DraftCmd struct {
	// Contract: inherit
	*cliutil.CmdBase
	require []string
	since   string
	write   bool
}

// NewDraftCmd builds the draft command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewDraftCmd() cliutil.Command {
	c := &DraftCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "draft",
		Usage:       "draft --since <version> [--require <packages>]... [--write]",
		Description: "Draft experimental contracts for everything lint reports as having none",
		Order:       4,
		FlagSets: []*cliutil.FlagSet{{
			Name: "draft",
			FlagDefs: []cliutil.FlagDef{
				requireFlag(&c.require),
				{Name: "since", Usage: "Release the contracts start in, such as v0.2.0 or \"v0.2.0 (2027-02-01)\"; without a date, today", String: &c.since},
				{Name: "write", Usage: "Change the files; without it, only list them", Bool: &c.write},
			},
		}},
	})
	return c
}

// Handle drafts the contracts.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *DraftCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath
	var config *Config

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	config = cliutil.ConfigAs[*Config](args.Config)
	err = Draft(DraftArgs{
		Dir:     dir,
		Require: requirePatterns(c.require, config),
		Config:  config,
		Since:   c.since,
		Write:   c.write,
		Writer:  args.Writer,
	})
end:
	return err
}
