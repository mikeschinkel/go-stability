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
type Config struct {
	// Require lists the package patterns whose every exported symbol must have
	// a contract. When it is empty, every importable package must have them.
	// The --require flag replaces it.
	Require []string `json:"require"`
	// Cover lists the kinds of contract beyond Go symbols that the module
	// covers completely, such as text.
	Cover []stability.ContractKind `json:"cover"`
	// TextFunctions lists more functions whose arguments are text.
	TextFunctions []string `json:"text_functions"`
}

// Config marks Config as a cliutil.Config.
func (*Config) Config() {}

// RootConfig marks Config as a cfgstore.RootConfig.
func (*Config) RootConfig() {}

// ApplyDefaults sets no patterns, which requires contracts for every exported
// symbol, and covers nothing beyond Go symbols.
func (c *Config) ApplyDefaults(cfgstore.DefaultsArgs) error {
	c.Require = []string{}
	c.Cover = []stability.ContractKind{}
	c.TextFunctions = []string{}
	return nil
}

// Normalize has nothing to clean.
func (*Config) Normalize(cfgstore.NormalizeArgs) error {
	return nil
}

// Validate reports empty patterns.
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
func (c *Config) Merge(args cfgstore.MergeArgs[*Config]) error {
	return args.Decode(c)
}

// LoadConfig is the app's cliutil.ConfigFunc.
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
