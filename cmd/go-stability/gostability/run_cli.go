// Package gostability is the go-stability command line: its commands, global
// options and config. The work itself is done by package stability.
package gostability

import (
	"errors"
	"log/slog"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/appinfo"
	"github.com/mikeschinkel/go-stability/stability"
)

const (
	appName    = "go-stability"
	appDescr   = "Read and check the stability contracts in a Go module (spec " + stability.SpecVersion + ")"
	configSlug = dt.PathSegment("go-stability")
	configFile = dt.RelFilepath("config.json")
)

// Version is set at build time with -ldflags "-X ...gostability.Version=v1.2.3".
var Version = "v0.0.0-dev"

// AppInfo describes the app for help output.
func AppInfo() appinfo.AppInfo {
	return appinfo.New(appinfo.Args{
		Name:        appName,
		Description: appDescr,
		Version:     dt.Version(Version),
		AppSlug:     configSlug,
		ConfigSlug:  configSlug,
		ConfigFile:  configFile,
		ExeName:     appName,
		InfoURL:     "https://github.com/mikeschinkel/go-stability",
	})
}

// RunCLI runs one command line and returns the process exit code.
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
