package cli

import (
	"fmt"
	"net/netip"

	"github.com/spf13/cobra"
)

// markRequired - пометка реквайрд флагов
func markRequired(cmd *cobra.Command, names ...string) error {
	for _, name := range names {
		if err := cmd.MarkFlagRequired(name); err != nil {
			return fmt.Errorf("mark flag --%s as required: %w", name, err)
		}
	}

	return nil
}

// validateIPv4 - валидация IPv4
func validateIPv4(value interface{}) error {
	ip, ok := value.(string)
	if !ok {
		return fmt.Errorf("must be a string")
	}

	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() {
		return fmt.Errorf("must be a valid IPv4 address")
	}

	return nil
}
