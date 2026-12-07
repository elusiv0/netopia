package engine

import "github.com/elusiv0/netopia/internal/network"

func checkACL(rules []network.ACLRule, packet network.Packet) bool {
	for _, rule := range rules {
		if !rule.Source.Contains(packet.Source) {
			continue
		}

		if !rule.Destination.Contains(packet.Destination) {
			continue
		}

		if rule.Protocol != network.ProtocolAny &&
			rule.Protocol != packet.Protocol {
			continue
		}

		if rule.Port != 0 && rule.Port != packet.Port {
			continue
		}

		return rule.Action == network.ActionAllow
	}

	return false
}
