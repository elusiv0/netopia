package cli

import (
	"fmt"

	"github.com/elusiv0/netopia/internal/app"
	"github.com/spf13/cobra"
)

// NewRootCommand - рут команда
func NewRootCommand(app *app.App) (*cobra.Command, error) {
	rootCmd := &cobra.Command{
		Use:           "netprobe",
		Short:         "Network analysis and diagnostics toolkit",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	reachCmd, err := NewReachCommand(app)
	if err != nil {
		return nil, fmt.Errorf("create reach command: %w", err)
	}

	rootCmd.AddCommand(reachCmd)

	return rootCmd, nil
}
