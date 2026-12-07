package network

import "fmt"

type Protocol uint8

const (
	ProtocolUnknown Protocol = iota
	ProtocolAny
	ProtocolTCP
	ProtocolUDP
)

func ParseProtocol(value string) (Protocol, error) {
	switch value {
	case "ip":
		return ProtocolAny, nil
	case "tcp":
		return ProtocolTCP, nil
	case "udp":
		return ProtocolUDP, nil
	default:
		return ProtocolUnknown, fmt.Errorf("unknown protocol %q", value)
	}
}

func (p Protocol) String() string {
	switch p {
	case ProtocolAny:
		return "ip"
	case ProtocolUDP:
		return "udp"
	case ProtocolTCP:
		return "tcp"
	default:
		return "unknown"
	}
}
