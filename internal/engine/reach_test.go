package engine

import (
	"net/netip"
	"testing"

	"github.com/elusiv0/netopia/internal/network"
)

func allowAllRule() network.ACLRule {
	return network.ACLRule{
		Action:      network.ActionAllow,
		Protocol:    network.ProtocolAny,
		Source:      netip.MustParsePrefix("0.0.0.0/0"),
		Destination: netip.MustParsePrefix("0.0.0.0/0"),
	}
}

func denyAllRule() network.ACLRule {
	return network.ACLRule{
		Action:      network.ActionDeny,
		Protocol:    network.ProtocolAny,
		Source:      netip.MustParsePrefix("0.0.0.0/0"),
		Destination: netip.MustParsePrefix("0.0.0.0/0"),
	}
}

func testPacket() network.Packet {
	return network.Packet{
		Source:      netip.MustParseAddr("10.0.1.10"),
		Destination: netip.MustParseAddr("10.0.3.20"),
		Protocol:    network.ProtocolTCP,
		Port:        22,
	}
}

func TestEngine_Reach(t *testing.T) {
	tests := []struct {
		name     string
		devices  []network.Device
		want     ReachStatus
		wantPath []string
	}{
		{
			name: "direct connected network",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Address: netip.MustParsePrefix("10.0.1.1/24"),
						},
						{
							Address: netip.MustParsePrefix("10.0.3.1/24"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want:     ReachStatusAllowed,
			wantPath: []string{"R1"},
		},
		{
			name: "route through multiple devices",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want:     ReachStatusAllowed,
			wantPath: []string{"R1", "R2"},
		},
		{
			name: "backtracking finds alternative route",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
						{Address: netip.MustParsePrefix("10.0.4.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.4.2"),
						},
						{
							Destination: netip.MustParsePrefix("10.0.0.0/8"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R3",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.4.2/24")},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want:     ReachStatusAllowed,
			wantPath: []string{"R1", "R2"},
		},
		{
			name: "routing loop",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.1"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want: ReachStatusUnreachable,
		},
		{
			name: "explicit ACL deny on transit device",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{denyAllRule()},
				},
			},
			want:     ReachStatusDenied,
			wantPath: []string{"R1", "R2"},
		},
		{
			name: "implicit ACL deny on transit device",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
				},
			},
			want:     ReachStatusDenied,
			wantPath: []string{"R1", "R2"},
		},
		{
			name: "denied first branch but allowed second branch",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
						{Address: netip.MustParsePrefix("10.0.4.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.4.2"),
						},
						{
							Destination: netip.MustParsePrefix("10.0.0.0/8"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.4.2/24")},
					},
					ACL: []network.ACLRule{denyAllRule()},
				},
				{
					Name: "R3",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want:     ReachStatusAllowed,
			wantPath: []string{"R1", "R3"},
		},
		{
			name: "looping first branch but allowed second branch",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
						{Address: netip.MustParsePrefix("10.0.4.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.4.2"),
						},
						{
							Destination: netip.MustParsePrefix("10.0.0.0/8"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.4.2/24")},
						{Address: netip.MustParsePrefix("10.0.5.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.5.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R3",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R4",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.5.2/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.5.1"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
			},
			want:     ReachStatusAllowed,
			wantPath: []string{"R1", "R3"},
		},
		{
			name: "both alternative branches denied",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.1.1/24")},
						{Address: netip.MustParsePrefix("10.0.2.1/24")},
						{Address: netip.MustParsePrefix("10.0.4.1/24")},
					},
					Routes: []network.Route{
						{
							Destination: netip.MustParsePrefix("10.0.3.0/24"),
							NextHop:     netip.MustParseAddr("10.0.4.2"),
						},
						{
							Destination: netip.MustParsePrefix("10.0.0.0/8"),
							NextHop:     netip.MustParseAddr("10.0.2.2"),
						},
					},
					ACL: []network.ACLRule{allowAllRule()},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.4.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.1/24")},
					},
					ACL: []network.ACLRule{denyAllRule()},
				},
				{
					Name: "R3",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.2.2/24")},
						{Address: netip.MustParsePrefix("10.0.3.2/24")},
					},
					ACL: []network.ACLRule{denyAllRule()},
				},
			},
			want:     ReachStatusDenied,
			wantPath: []string{"R1", "R2"},
		},
		{
			name: "source device not found",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{Address: netip.MustParsePrefix("10.0.10.1/24")},
					},
				},
			},
			want: ReachStatusUnreachable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := &Engine{
				devices: tt.devices,
			}

			got, err := engine.Reach(testPacket())
			if err != nil {
				t.Fatalf("Reach() error = %v", err)
			}

			if got.Status != tt.want {
				t.Errorf("Reach() status = %v, want %v", got.Status, tt.want)
			}

			if len(got.Path) != len(tt.wantPath) {
				t.Fatalf("Reach() path = %v, want %v", got.Path, tt.wantPath)
			}

			for i := range tt.wantPath {
				if got.Path[i] != tt.wantPath[i] {
					t.Errorf("Reach() path[%d] = %q, want %q", i, got.Path[i], tt.wantPath[i])
				}
			}
		})
	}
}
