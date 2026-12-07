package network

import "net/netip"

type Interface struct {
	Name    string
	Address netip.Prefix
}
