//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*ChangelogCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewChangelogCmd)
}

// ChangelogCmd reports changes that the changelog doesn't name.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type ChangelogCmd struct {
	// Contract: inherit
	*cliutil.CmdBase
	from    string
	release string
	write   bool
}

// NewChangelogCmd builds the changelog command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewChangelogCmd() cliutil.Command {
	c := &ChangelogCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "changelog",
		Usage:       "changelog [--from <version>] [--release <version>] [--write]",
		Description: "Report every change since an earlier release that CHANGELOG.md does not name",
		Order:       6,
		FlagSets: []*cliutil.FlagSet{{
			Name: "changelog",
			FlagDefs: []cliutil.FlagDef{
				{Name: "from", Usage: "Earlier version to compare with; without it, the latest release", String: &c.from},
				{Name: "release", Usage: "Version about to be released; its heading must be in the changelog", String: &c.release},
				{Name: "write", Usage: "Add a draft of each missing entry", Bool: &c.write},
			},
		}},
	})
	return c
}

// Handle checks the changelog.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *ChangelogCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	err = Changelog(ChangelogArgs{
		Dir:     dir,
		Config:  cliutil.ConfigAs[*Config](args.Config),
		From:    c.from,
		Release: c.release,
		Write:   c.write,
		Writer:  args.Writer,
	})
end:
	return err
}
