package gostability

import (
	"github.com/mikeschinkel/go-cliutil"
)

// requireFlag is the --require flag that lint and status share.
func requireFlag(patterns *[]string) cliutil.FlagDef {
	return cliutil.FlagDef{
		Name:    "require",
		Usage:   "Packages whose every exported symbol must have a contract (default: all that other modules can import; repeatable; replaces the config file's list)",
		Strings: patterns,
		Split:   true,
		Example: "./extension/...",
	}
}

// requirePatterns returns the flag's patterns, or the config's without any.
func requirePatterns(flag []string, config *Config) (patterns []string) {
	patterns = flag
	if len(patterns) == 0 {
		patterns = config.Require
	}
	return patterns
}
