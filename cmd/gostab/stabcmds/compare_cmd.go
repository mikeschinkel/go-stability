//stability:spec v0.1

package stabcmds

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
)

var _ cliutil.CommandHandler = (*CompareCmd)(nil)

func init() {
	cliutil.RegisterCommand(NewCompareCmd)
}

// CompareCmd reports changes that break an earlier release's contracts.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type CompareCmd struct {
	// Contract: inherit
	*cliutil.CmdBase
	from    string
	release string
	json    bool
}

// NewCompareCmd builds the compare command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func NewCompareCmd() cliutil.Command {
	c := &CompareCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name:        "compare",
		Usage:       "compare [--from <version>] [--release <version>] [--json]",
		Description: "Report every change since an earlier release that breaks one of its contracts",
		Order:       5,
		FlagSets: []*cliutil.FlagSet{{
			Name: "compare",
			FlagDefs: []cliutil.FlagDef{
				{Name: "from", Usage: "Earlier version to compare with; without it, the latest release", String: &c.from},
				{Name: "release", Usage: "Version about to be released; without it, allow what a minor release may change", String: &c.release},
				{Name: "json", Usage: "Write the changes and problems as JSON", Bool: &c.json},
			},
		}},
	})
	return c
}

// Handle compares the module.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *CompareCmd) Handle(args cliutil.HandleArgs) (err error) {
	var dir dt.DirPath

	dir, err = args.OptionsAs[*Options]().Dir()
	if err != nil {
		goto end
	}
	err = Compare(CompareArgs{
		Dir:     dir,
		Config:  cliutil.ConfigAs[*Config](args.Config),
		From:    c.from,
		Release: c.release,
		JSON:    c.json,
		Writer:  args.Writer,
	})
end:
	return err
}
