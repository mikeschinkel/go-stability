//stability:spec v0.1

package stabcmds

import (
	"errors"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-stability/stability"
)

var _ cliutil.Config = (*Config)(nil)

// Config is .go-stability/config.json in the module's root. There is no
// per-user config, so lint gives the same answer on every computer.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
type Config struct {
	// Require lists the package patterns whose every exported symbol must have
	// a contract. When it is empty, every importable package must have them.
	// The --require flag replaces it.
	//
	// Contract: inherit
	Require []string `json:"require"`
	// Cover lists the kinds of contract beyond Go symbols that the module
	// covers completely, such as text.
	//
	// Contract: inherit
	Cover []stability.ContractKind `json:"cover"`
	// TextFunctions lists more functions whose arguments are text.
	//
	// Contract: inherit
	TextFunctions []string `json:"text_functions"`
}

// Config marks Config as a cliutil.Config.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (*Config) Config() {}

// RootConfig marks Config as a cfgstore.RootConfig.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (*Config) RootConfig() {}

// ApplyDefaults sets no patterns, which requires contracts for every exported
// symbol, and covers nothing beyond Go symbols.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *Config) ApplyDefaults(cfgstore.DefaultsArgs) error {
	c.Require = []string{}
	c.Cover = []stability.ContractKind{}
	c.TextFunctions = []string{}
	return nil
}

// Normalize has nothing to clean.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (*Config) Normalize(cfgstore.NormalizeArgs) error {
	return nil
}

// Validate reports empty patterns.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *Config) Validate(args cfgstore.ValidateArgs) (err error) {
	for _, pattern := range c.Require {
		if pattern == "" {
			err = NewErr(ErrInvalidConfig, args.SourceFile.ErrKV(), "require", pattern, "reason", "a pattern must not be empty")
			goto end
		}
	}
end:
	return err
}

// Merge decodes the file over the defaults.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func (c *Config) Merge(args cfgstore.MergeArgs[*Config]) error {
	return args.Decode(c)
}

// LoadConfig is the app's cliutil.ConfigFunc.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func LoadConfig(args cliutil.ConfigArgs) (cfg cliutil.Config, err error) {
	var dir dt.DirPath
	var provider *cfgstore.DirsProvider
	var c *Config

	dir, err = moduleDir(dirFlag(args.Flags))
	if err != nil {
		goto end
	}
	dir, err = dir.Abs()
	if err != nil {
		err = NewErr(ErrInvalidDir, "dir", dir, err)
		goto end
	}
	provider = cfgstore.DefaultDirsProvider()
	provider.ProjectDirFunc = func() (dt.DirPath, error) {
		return dir, nil
	}
	c, err = cfgstore.LoadConfig[Config, *Config](cfgstore.LoadConfigArgs{
		ConfigSlug:   configSlug,
		ConfigFile:   configFile,
		DirTypes:     []cfgstore.DirType{cfgstore.ProjectConfigDirType},
		DirsProvider: provider,
	})
	if errors.Is(err, cfgstore.ErrNotValidConfigDirsAvailable) {
		// The module has no config file, which is fine.
		c = &Config{}
		err = c.ApplyDefaults(cfgstore.DefaultsArgs{})
	}
	if err != nil {
		goto end
	}
	cfg = c
end:
	return cfg, err
}

// dirFlag returns the --dir value, which is parsed before config loads.
func dirFlag(flags cliutil.Flags) (dir string) {
	var flag cliutil.Flag
	var ok bool

	flag, ok = flags.Get(dirFlagName)
	if !ok {
		goto end
	}
	dir, ok = flag.Value.(string)
	if !ok {
		dir = "."
	}
end:
	return dir
}
