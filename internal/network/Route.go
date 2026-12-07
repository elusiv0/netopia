package network

import "net/netip"

type Route struct {
	Destination netip.Prefix
	NextHop     netip.Addr
}
