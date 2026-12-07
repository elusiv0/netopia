package engine

import (
	"net/netip"
	"testing"

	"github.com/elusiv0/netopia/internal/network"
)

func TestEngine_findSourceDevice(t *testing.T) {
	tests := []struct {
		name      string
		devices   []network.Device
		source    string
		wantName  string
		wantError bool
	}{
		{
			name: "source device found",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.1.1/24"),
						},
					},
				},
			},
			source:   "10.0.1.10",
			wantName: "R1",
		},
		{
			name: "source device not found",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.1.1/24"),
						},
					},
				},
			},
			source: "10.0.2.10",
		},
		{
			name: "ambiguous source device",
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.1.1/24"),
						},
					},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.1.2/24"),
						},
					},
				},
			},
			source:    "10.0.1.10",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &Engine{
				devices: tt.devices,
			}

			source := netip.MustParseAddr(tt.source)

			got, err := e.findSourceDevice(source)

			if (err != nil) != tt.wantError {
				t.Fatalf("findSourceDevice() error = %v, wantError %v", err, tt.wantError)
			}

			if err != nil {
				return
			}

			if tt.wantName == "" {
				if got != nil {
					t.Fatalf("expected nil device, got %q", got.Name)
				}
				return
			}

			if got == nil {
				t.Fatal("expected device, got nil")
			}

			if got.Name != tt.wantName {
				t.Errorf("expected device %q, got %q", tt.wantName, got.Name)
			}
		})
	}
}

func TestEngine_FindRouteDecisions(t *testing.T) {
	tests := []struct {
		name          string
		device        network.Device
		destination   string
		wantPrefixes  []string
		wantNextHops  []string
		wantConnected []bool
	}{
		{
			name: "multiple static routes sorted by LPM",
			device: network.Device{
				Routes: []network.Route{
					{
						Destination: netip.MustParsePrefix("10.0.0.0/8"),
						NextHop:     netip.MustParseAddr("10.0.2.2"),
					},
					{
						Destination: netip.MustParsePrefix("10.0.10.0/24"),
						NextHop:     netip.MustParseAddr("10.0.2.3"),
					},
					{
						Destination: netip.MustParsePrefix("10.0.10.0/25"),
						NextHop:     netip.MustParseAddr("10.0.2.4"),
					},
					{
						Destination: netip.MustParsePrefix("192.168.0.0/16"),
						NextHop:     netip.MustParseAddr("192.168.1.1"),
					},
				},
			},
			destination: "10.0.10.20",
			wantPrefixes: []string{
				"10.0.10.0/25",
				"10.0.10.0/24",
				"10.0.0.0/8",
			},
			wantNextHops: []string{
				"10.0.2.4",
				"10.0.2.3",
				"10.0.2.2",
			},
			wantConnected: []bool{false, false, false},
		},
		{
			name: "connected and static routes sorted together",
			device: network.Device{
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.10.1/24"),
					},
				},
				Routes: []network.Route{
					{
						Destination: netip.MustParsePrefix("10.0.0.0/8"),
						NextHop:     netip.MustParseAddr("10.0.2.2"),
					},
					{
						Destination: netip.MustParsePrefix("10.0.10.128/25"),
						NextHop:     netip.MustParseAddr("10.0.2.3"),
					},
				},
			},
			destination: "10.0.10.20",
			wantPrefixes: []string{
				"10.0.10.1/24",
				"10.0.0.0/8",
			},
			wantNextHops: []string{
				"",
				"10.0.2.2",
			},
			wantConnected: []bool{true, false},
		},
		{
			name: "equal prefix routes preserve configuration order",
			device: network.Device{
				Routes: []network.Route{
					{
						Destination: netip.MustParsePrefix("10.0.10.0/24"),
						NextHop:     netip.MustParseAddr("10.0.2.2"),
					},
					{
						Destination: netip.MustParsePrefix("10.0.10.0/24"),
						NextHop:     netip.MustParseAddr("10.0.2.3"),
					},
				},
			},
			destination:  "10.0.10.20",
			wantPrefixes: []string{"10.0.10.0/24", "10.0.10.0/24"},
			wantNextHops: []string{"10.0.2.2", "10.0.2.3"},
			wantConnected: []bool{
				false,
				false,
			},
		},
		{
			name: "no matching routes",
			device: network.Device{
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.1.1/24"),
					},
				},
				Routes: []network.Route{
					{
						Destination: netip.MustParsePrefix("172.16.0.0/16"),
						NextHop:     netip.MustParseAddr("172.16.0.1"),
					},
				},
			},
			destination: "192.168.1.10",
		},
		{
			name: "only connected route",
			device: network.Device{
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.10.1/24"),
					},
				},
			},
			destination:   "10.0.10.20",
			wantPrefixes:  []string{"10.0.10.1/24"},
			wantNextHops:  []string{""},
			wantConnected: []bool{true},
		},
		{
			name: "only static route",
			device: network.Device{
				Routes: []network.Route{
					{
						Destination: netip.MustParsePrefix("10.0.10.0/24"),
						NextHop:     netip.MustParseAddr("10.0.2.2"),
					},
				},
			},
			destination:   "10.0.10.20",
			wantPrefixes:  []string{"10.0.10.0/24"},
			wantNextHops:  []string{"10.0.2.2"},
			wantConnected: []bool{false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			destination := netip.MustParseAddr(tt.destination)

			got := (&Engine{}).findRouteDecisions(
				&tt.device,
				destination,
			)

			if len(got) != len(tt.wantPrefixes) {
				t.Fatalf(
					"len(decisions) = %d, want %d; got: %+v",
					len(got),
					len(tt.wantPrefixes),
					got,
				)
			}

			for i, decision := range got {
				if decision.destination.String() != tt.wantPrefixes[i] {
					t.Errorf(
						"decision[%d].destination = %s, want %s",
						i,
						decision.destination,
						tt.wantPrefixes[i],
					)
				}

				if tt.wantNextHops[i] == "" {
					if decision.nextHop.IsValid() {
						t.Errorf(
							"decision[%d].nextHop = %s, want invalid",
							i,
							decision.nextHop,
						)
					}
				} else if decision.nextHop.String() != tt.wantNextHops[i] {
					t.Errorf(
						"decision[%d].nextHop = %s, want %s",
						i,
						decision.nextHop,
						tt.wantNextHops[i],
					)
				}

				if decision.connected != tt.wantConnected[i] {
					t.Errorf(
						"decision[%d].connected = %v, want %v",
						i,
						decision.connected,
						tt.wantConnected[i],
					)
				}
			}
		})
	}
}

func TestEngine_ResolveNextHop(t *testing.T) {
	tests := []struct {
		name          string
		currentDevice network.Device
		devices       []network.Device
		nextHop       string
		wantDevice    string
		wantErr       bool
	}{
		{
			name: "next-hop found in directly connected network",
			currentDevice: network.Device{
				Name: "R1",
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.2.1/24"),
					},
				},
			},
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.2.1/24"),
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
					},
				},
			},
			nextHop:    "10.0.2.2",
			wantDevice: "R2",
		},
		{
			name: "next-hop not found",
			currentDevice: network.Device{
				Name: "R1",
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.2.1/24"),
					},
				},
			},
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.2.1/24"),
						},
					},
				},
			},
			nextHop: "10.0.2.2",
			wantErr: true,
		},
		{
			name: "next-hop outside directly connected networks",
			currentDevice: network.Device{
				Name: "R1",
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.2.1/24"),
					},
				},
			},
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.2.1/24"),
						},
					},
				},
				{
					Name: "R2",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("192.168.1.2/24"),
						},
					},
				},
			},
			nextHop: "192.168.1.2",
			wantErr: true,
		},
		{
			name: "ambiguous next-hop",
			currentDevice: network.Device{
				Name: "R0",
				Interfaces: []network.Interface{
					{
						Name:    "eth0",
						Address: netip.MustParsePrefix("10.0.2.1/24"),
					},
				},
			},
			devices: []network.Device{
				{
					Name: "R1",
					Interfaces: []network.Interface{
						{
							Name:    "eth0",
							Address: netip.MustParsePrefix("10.0.2.2/24"),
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
					},
				},
			},
			nextHop: "10.0.2.2",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &Engine{
				devices: tt.devices,
			}

			got, err := e.resolveNextHop(
				&tt.currentDevice,
				netip.MustParseAddr(tt.nextHop),
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"resolveNextHop() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}

			if err != nil {
				return
			}

			if got == nil {
				t.Fatal("expected device, got nil")
			}

			if got.Name != tt.wantDevice {
				t.Errorf(
					"device = %s, want %s",
					got.Name,
					tt.wantDevice,
				)
			}
		})
	}
}
