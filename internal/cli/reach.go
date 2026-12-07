package cli

import (
	"fmt"
	"strings"

	"github.com/elusiv0/netopia/internal/app"
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/spf13/cobra"
)

type ReachFlags struct {
	Src   string
	Dst   string
	Proto string
	Port  int
}

// NewReachCommand - иницилиация команды проверки доступности src -> dst
func NewReachCommand(app *app.App) (*cobra.Command, error) {
	opts := &ReachFlags{}

	cmd := &cobra.Command{
		Use:   "reach",
		Short: "Check IP packet reachability",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateReachOptions(opts); err != nil {
				return err
			}

			return handleReachCommand(cmd, app, opts)
		},
	}

	flags := cmd.Flags()

	flags.StringVar(&opts.Src, "src", "", "Source IPv4 address")
	flags.StringVar(&opts.Dst, "dst", "", "Destination IPv4 address")
	flags.StringVar(&opts.Proto, "proto", "", "Protocol (tcp or udp)")
	flags.IntVar(&opts.Port, "port", 0, "Destination port")

	if err := markRequired(cmd, "src", "dst", "proto", "port"); err != nil {
		return nil, fmt.Errorf("markRequired: %w", err)
	}

	return cmd, nil
}

// handleReachCommand - хэндлер reach
func handleReachCommand(
	cmd *cobra.Command,
	app *app.App,
	opts *ReachFlags,
) error {
	packet, err := mapReachFlagsToPacket(opts)
	if err != nil {
		return fmt.Errorf("map reach flags to packet: %w", err)
	}

	result, err := app.Reach(packet)
	if err != nil {
		return fmt.Errorf("check packet reachability: %w", err)
	}

	cmd.Printf("Status: %s\n", result.Status)
	cmd.Printf("Path: %v\n", result.Path)

	return nil
}

var supportedProtocols = []interface{}{
	"tcp",
	"udp",
}

// validateReachOptions - валидация флагов переданных
func validateReachOptions(opts *ReachFlags) error {
	opts.Proto = strings.ToLower(opts.Proto)

	return validation.ValidateStruct(opts,
		validation.Field(
			&opts.Src,
			validation.Required,
			validation.By(validateIPv4),
		),
		validation.Field(
			&opts.Dst,
			validation.Required,
			validation.By(validateIPv4),
		),
		validation.Field(
			&opts.Proto,
			validation.Required,
			validation.In(supportedProtocols...),
		),
		validation.Field(
			&opts.Port,
			validation.Required,
			validation.Min(1),
			validation.Max(65535),
		),
	)
}
