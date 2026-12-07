package network

import "net/netip"

type ACLRule struct {
	Action      Action
	Protocol    Protocol
	Source      netip.Prefix
	Destination netip.Prefix
	Port        uint16
}
