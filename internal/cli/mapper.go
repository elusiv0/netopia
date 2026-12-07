package cli

import (
	"fmt"
	"net/netip"

	"github.com/elusiv0/netopia/internal/network"
)

func mapReachFlagsToPacket(opts *ReachFlags) (network.Packet, error) {
	src, err := netip.ParseAddr(opts.Src)
	if err != nil {
		return network.Packet{}, fmt.Errorf("parse source IP: %w", err)
	}

	if !src.Is4() {
		return network.Packet{}, fmt.Errorf("source IP must be IPv4")
	}

	dst, err := netip.ParseAddr(opts.Dst)
	if err != nil {
		return network.Packet{}, fmt.Errorf("parse destination IP: %w", err)
	}

	if !dst.Is4() {
		return network.Packet{}, fmt.Errorf("destination IP must be IPv4")
	}

	protocol, err := network.ParseProtocol(opts.Proto)
	if err != nil {
		return network.Packet{}, fmt.Errorf("parse protocol: %w", err)
	}

	if opts.Port < 1 || opts.Port > 65535 {
		return network.Packet{}, fmt.Errorf("port must be between 1 and 65535")
	}

	return network.Packet{
		Source:      src,
		Destination: dst,
		Protocol:    protocol,
		Port:        uint16(opts.Port),
	}, nil
}
