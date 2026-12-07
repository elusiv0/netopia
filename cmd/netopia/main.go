package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/elusiv0/netopia/internal/app"
	"github.com/elusiv0/netopia/internal/appconfig"
	"github.com/elusiv0/netopia/internal/cli"
	"github.com/elusiv0/netopia/internal/config"
	"github.com/elusiv0/netopia/internal/engine"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "netprobe: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	loader := config.NewLoader(appconfig.DefaultConfigDir)

	networkEngine, err := engine.NewEngine(loader)
	if err != nil {
		return fmt.Errorf("initialize engine: %w", err)
	}

	application := app.New(networkEngine)

	rootCmd, err := cli.NewRootCommand(application)
	if err != nil {
		return fmt.Errorf("initialize CLI: %w", err)
	}

	rootCmd.SetContext(ctx)

	if err := rootCmd.Execute(); err != nil {
		return fmt.Errorf("execute CLI: %w", err)
	}

	return nil
}
