package config

import (
	"net/netip"
	"reflect"
	"strings"
	"testing"

	"github.com/elusiv0/netopia/internal/network"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		want       []network.Device
		wantErr    bool
		errMessage string
	}{
		{
			name: "multiple devices with all directives",
			input: `
device: R1
interface: eth0 10.0.1.1/24
interface: eth1 10.0.2.1/24
route: 10.0.3.0/24 via 10.0.2.2
acl: deny tcp 10.0.1.0/24 -> 10.0.3.0/24 port 22
acl: allow ip any -> any

device: R2
interface: eth0 10.0.2.2/24
interface: eth1 10.0.3.1/24
acl: allow ip any -> any
`,
			want: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.1.1/24"),
						},
						{
							Name:    "eth1",
							Address: netip.MustParsePrefix("10.0.2.1/24"),
						},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{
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
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.2.2/24"),
						},
						{
							Name:    "eth1",
							Address: netip.MustParsePrefix("10.0.3.1/24"),
						},
					},
					ACL: []network.ACLRule{
						{
							Action:      network.ActionAllow,
							Protocol:    network.ProtocolAny,
							Source:      netip.MustParsePrefix("0.0.0.0/0"),
							Destination: netip.MustParsePrefix("0.0.0.0/0"),
						},
					},
				},
			},
		},
		{
			name:  "empty config",
			input: "",
		},
		{
			name: "comments and empty lines",
			input: `
# Router configuration

# Another comment

`,
		},
		{
			name: "unknown directive",
			input: `device: R1
unknown: value`,
			wantErr:    true,
			errMessage: `line 2: unknown directive "unknown"`,
		},
		{
			name:       "missing colon",
			input:      `device R1`,
			wantErr:    true,
			errMessage: "line 1: invalid directive",
		},
		{
			name:       "empty device name",
			input:      `device:`,
			wantErr:    true,
			errMessage: "line 1: device name is empty",
		},
		{
			name:       "interface before device",
			input:      `interface: eth0 10.0.1.1/24`,
			wantErr:    true,
			errMessage: "line 1: interface declared before device",
		},
		{
			name: "invalid interface address",
			input: `device: R1
interface: eth0 invalid`,
			wantErr:    true,
			errMessage: "invalid interface address",
		},
		{
			name: "invalid route",
			input: `device: R1
route: 10.0.3.0/24 through 10.0.2.2`,
			wantErr:    true,
			errMessage: "expected destination via next-hop",
		},
		{
			name: "invalid next hop",
			input: `device: R1
route: 10.0.3.0/24 via invalid`,
			wantErr:    true,
			errMessage: "invalid next-hop address",
		},
		{
			name: "invalid ACL action",
			input: `device: R1
acl: reject tcp any -> any`,
			wantErr:    true,
			errMessage: `unknown action "reject"`,
		},
		{
			name: "invalid ACL protocol",
			input: `device: R1
acl: allow icmp any -> any`,
			wantErr:    true,
			errMessage: `unknown protocol "icmp"`,
		},
		{
			name: "invalid ACL port",
			input: `device: R1
acl: allow tcp any -> any port abc`,
			wantErr:    true,
			errMessage: `invalid port "abc"`,
		},
		{
			name: "invalid ACL syntax",
			input: `device: R1
acl: allow tcp any any`,
			wantErr:    true,
			errMessage: "expected action protocol source -> destination",
		},
		{
			name:       "ACL before device",
			input:      `acl: allow ip any -> any`,
			wantErr:    true,
			errMessage: "line 1: ACL declared before device",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.input))

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !strings.Contains(err.Error(), tt.errMessage) {
					t.Fatalf(
						"expected error containing %q, got %q",
						tt.errMessage,
						err.Error(),
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("unexpected result:\ngot:  %#v\nwant: %#v", got, tt.want)
			}
		})
	}
}
