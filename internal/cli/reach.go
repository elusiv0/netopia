package cli

import (
	"fmt"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/spf13/cobra"
)

type ReachFlags struct {
	src   string
	dst   string
	proto string
	port  int
}

// NewReachCommand - иницилиация команды проверки доступности src -> dst
func NewReachCommand() (*cobra.Command, error) {
	opts := &ReachFlags{}

	cmd := &cobra.Command{
		Use:   "reach",
		Short: "Check IP packet reachability",
		Args:  cobra.NoArgs,

		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateReachOptions(opts); err != nil {
				return err
			}

			return handleReachCommand(opts)
		},
	}

	flags := cmd.Flags()

	flags.StringVar(&opts.src, "src", "", "Source IPv4 address")
	flags.StringVar(&opts.dst, "dst", "", "Destination IPv4 address")
	flags.StringVar(&opts.proto, "proto", "", "Protocol (tcp or udp)")
	flags.IntVar(&opts.port, "port", 0, "Destination port")

	if err := markRequired(cmd, "src", "dst", "proto", "port"); err != nil {
		return nil, fmt.Errorf("markRequired: %w", err)
	}

	return cmd, nil
}

// handleReachCommand - хэндлер reach
func handleReachCommand(opts *ReachFlags) error {
	// анимлементед пока что

	fmt.Print(opts)
	return nil
}

var supportedProtocols = []interface{}{
	"tcp",
	"udp",
}

// validateReachOptions - валидация флагов переданных
func validateReachOptions(opts *ReachFlags) error {
	opts.proto = strings.ToLower(opts.proto)

	return validation.ValidateStruct(opts,
		validation.Field(
			&opts.src,
			validation.Required,
			validation.By(validateIPv4),
		),
		validation.Field(
			&opts.dst,
			validation.Required,
			validation.By(validateIPv4),
		),
		validation.Field(
			&opts.proto,
			validation.Required,
			validation.In(supportedProtocols...),
		),
		validation.Field(
			&opts.port,
			validation.Required,
			validation.Min(1),
			validation.Max(65535),
		),
	)
}
