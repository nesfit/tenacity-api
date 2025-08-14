package cmd

import (
	"log/slog"
	"os"

	"github.com/alecthomas/kong"

	"github.com/nesfit/tenacity-api/internal/config"
	"github.com/nesfit/tenacity-api/internal/controller"
)

var (
	Version string

	cli struct {
		Config string `help:"Config file path."`
	}
)

func Execute() {
	ctx := kong.Parse(&cli,
		kong.Name("tenacity-blockchain-api"),
		kong.Description("API Gatway for the TENACITy Blockchain Subsystem"),
		kong.UsageOnError(),
	)

	switch ctx.Command() {
	default:
		cfg := config.Init(cli.Config, Version)

		slog.Info(
			"Starting Tenacity Blockchain API Gateway",
			"version", Version,
		)

		err := controller.Run(cfg)

		if err != nil {
			slog.Error(
				"Fatal error encountered, exiting",
				"error", err,
			)
			os.Exit(1)
		}
	}
}
