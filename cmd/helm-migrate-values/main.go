package main

import (
	"fmt"
	"github.com/seeq12/helm-migrate-values/pkg"
	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/cli"
	"log"
	"os"
)

// this loads settings from environment variables as well as the command line flags
var settings = cli.New()

func init() {
	log.SetFlags(log.Lshortfile)
}

func main() {
	logger := *pkg.NewLogger(settings.Debug)
	logger.Debug("Debug mode enabled")

	// Don't slog.SetDefault here: that would route the standard log package, which pkg.Logger writes debug output
	// through, into slog and change the plugin's output format.
	var actionConfig = action.NewConfiguration(action.ConfigurationSetLogger(logger.HelmLogHandler()))

	cmd, err := NewRootCmd(actionConfig, settings, os.Stdout, logger)
	if err != nil {
		logger.Warning("%+v", err)
		os.Exit(1)
	}

	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
	}
}
