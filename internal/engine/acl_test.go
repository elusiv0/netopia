package engine

import (
	"net/netip"
	"testing"

	"github.com/elusiv0/netopia/internal/network"
)

func TestCheckACL(t *testing.T) {
	packet := network.Packet{
		Source:      netip.MustParseAddr("10.0.1.10"),
		Destination: netip.MustParseAddr("10.0.3.20"),
		Protocol:    network.ProtocolTCP,
		Port:        22,
	}

	tests := []struct {
		name  string
		rules []network.ACLRule
		want  bool
	}{
		{
			name: "allow matching rule",
			rules: []network.ACLRule{
				{
					Action:      network.ActionAllow,
					Protocol:    network.ProtocolAny,
					Source:      netip.MustParsePrefix("0.0.0.0/0"),
					Destination: netip.MustParsePrefix("0.0.0.0/0"),
				},
			},
			want: true,
		},
		{
			name: "deny matching rule",
			rules: []network.ACLRule{
				{
					Action:      network.ActionDeny,
					Protocol:    network.ProtocolTCP,
					Source:      netip.MustParsePrefix("10.0.1.0/24"),
					Destination: netip.MustParsePrefix("10.0.3.0/24"),
					Port:        22,
				},
			},
			want: false,
		},
		{
			name: "first matching rule wins",
			rules: []network.ACLRule{
				{
					Action:      network.ActionDeny,
					Protocol:    network.ProtocolTCP,
					Source:      netip.MustParsePrefix("10.0.1.0/24"),
					Destination: netip.MustParsePrefix("10.0.3.0/24"),
					Port:        22,
				},
				{
					Action:      network.ActionAllow,
					Protocol:    network.ProtocolAny,
					Source:      netip.MustParsePrefix("0.0.0.0/0"),
					Destination: netip.MustParsePrefix("0.0.0.0/0"),
				},
			},
			want: false,
		},
		{
			name: "port mismatch",
			rules: []network.ACLRule{
				{
					Action:      network.ActionDeny,
					Protocol:    network.ProtocolTCP,
					Source:      netip.MustParsePrefix("10.0.1.0/24"),
					Destination: netip.MustParsePrefix("10.0.3.0/24"),
					Port:        443,
				},
				{
					Action:      network.ActionAllow,
					Protocol:    network.ProtocolAny,
					Source:      netip.MustParsePrefix("0.0.0.0/0"),
					Destination: netip.MustParsePrefix("0.0.0.0/0"),
				},
			},
			want: true,
		},
		{
			name:  "implicit deny",
			rules: nil,
			want:  false,
		},
		{
			name: "protocol mismatch",
			rules: []network.ACLRule{
				{
					Action:      network.ActionDeny,
					Protocol:    network.ProtocolUDP,
					Source:      netip.MustParsePrefix("10.0.1.0/24"),
					Destination: netip.MustParsePrefix("10.0.3.0/24"),
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			device := &network.Device{
				Name: "FW1",
				ACL:  tt.rules,
			}

			got := checkACL(device.ACL, packet)
			if got != tt.want {
				t.Errorf("checkACL() = %v, want %v", got, tt.want)
			}
		})
	}
}
