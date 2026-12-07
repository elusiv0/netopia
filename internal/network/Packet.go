package network

import "net/netip"

type Packet struct {
	Source      netip.Addr
	Destination netip.Addr
	Protocol    Protocol
	Port        uint16
}
