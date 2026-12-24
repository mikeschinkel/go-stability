//stability:spec v0.1

// Package stabcmds is the gostab command line: its commands, global
// options and config. The work itself is done by package stability.
package stabcmds

import (
	"errors"
	"log/slog"
	"runtime/debug"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/appinfo"
	"golang.org/x/mod/semver"
)

const (
	appName    = "gostab"
	appDescr   = "Read and lint the stability contracts in a Go module"
	configSlug = dt.PathSegment("go-stability")
	configFile = dt.RelFilepath("config.json")
	modulePath = "github.com/mikeschinkel/go-stability/cmd/gostab"
	devVersion = dt.Version("v0.0.0-dev")
)

// AppInfo describes the app for help output.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func AppInfo() appinfo.AppInfo {
	return appinfo.New(appinfo.Args{
		Name:        appName,
		Description: appDescr,
		Version:     version(),
		AppSlug:     configSlug,
		ConfigSlug:  configSlug,
		ConfigFile:  configFile,
		ExeName:     appName,
		InfoURL:     "https://github.com/mikeschinkel/go-stability",
	})
}

// version returns the module version that Go recorded in the executable, such
// as v0.1.0 when it was installed with go install.
func version() (v dt.Version) {
	var info *debug.BuildInfo
	var ok bool

	v = devVersion
	info, ok = debug.ReadBuildInfo()
	if !ok {
		goto end
	}
	if info.Main.Path != modulePath {
		goto end
	}
	if !semver.IsValid(info.Main.Version) {
		goto end
	}
	v = dt.Version(info.Main.Version)
end:
	return v
}

// RunCLI runs one command line and returns the process exit code.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-24)
func RunCLI(words []string) (code int) {
	var err error
	var logger *slog.Logger

	err = cliutil.Initialize()
	if err != nil {
		cliutil.Stderrf("Error: %v\n", err)
		code = cliutil.ExitInitializationError
		goto end
	}
	logger = slog.New(slog.DiscardHandler)
	cfgstore.SetLogger(logger)
	err = cliutil.NewCmdRunner(cliutil.CmdRunnerArgs{
		AppInfo: AppInfo(),
		Logger:  logger,
		Config:  LoadConfig,
		Options: NewOptions,
	}).Run(words)
	if err != nil && !errors.Is(err, cliutil.ErrOmitUserNotify) {
		cliutil.Stderrf("Error: %v\n", err)
	}
	code = cliutil.ExitCode(err)
end:
	return code
}
