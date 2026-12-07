package engine

import (
	"fmt"
	"net/netip"
	"sort"

	"github.com/elusiv0/netopia/internal/network"
)

type routeDecision struct {
	destination netip.Prefix
	nextHop     netip.Addr
	connected   bool
}

func (e *Engine) findRouteDecisions(
	device *network.Device,
	destination netip.Addr,
) []routeDecision {
	var decisions []routeDecision

	for i := range device.Routes {
		route := &device.Routes[i]

		if !route.Destination.Contains(destination) {
			continue
		}

		decisions = append(decisions, routeDecision{
			destination: route.Destination,
			nextHop:     route.NextHop,
		})
	}

	for i := range device.Interfaces {
		iface := &device.Interfaces[i]

		if !iface.Address.Contains(destination) {
			continue
		}

		decisions = append(decisions, routeDecision{
			destination: iface.Address,
			connected:   true,
		})
	}

	sort.SliceStable(decisions, func(i, j int) bool {
		return decisions[i].destination.Bits() >
			decisions[j].destination.Bits()
	})

	return decisions
}

func (e *Engine) findSourceDevice(
	source netip.Addr,
) (*network.Device, error) {
	var found *network.Device

	for i := range e.devices {
		device := &e.devices[i]

		for _, iface := range device.Interfaces {
			if !iface.Address.Contains(source) {
				continue
			}

			if found != nil {
				return nil, fmt.Errorf(
					"ambiguous source %s: matched devices %q and %q",
					source,
					found.Name,
					device.Name,
				)
			}

			found = device
			break
		}
	}

	return found, nil
}

func (e *Engine) resolveNextHop(
	currentDevice *network.Device,
	nextHop netip.Addr,
) (*network.Device, error) {
	reachable := false

	for _, iface := range currentDevice.Interfaces {
		if iface.Address.Contains(nextHop) {
			reachable = true
			break
		}
	}

	if !reachable {
		return nil, fmt.Errorf(
			"next-hop %s is not reachable from device %q",
			nextHop,
			currentDevice.Name,
		)
	}

	var found *network.Device

	for i := range e.devices {
		device := &e.devices[i]

		for _, iface := range device.Interfaces {
			if iface.Address.Addr() != nextHop {
				continue
			}

			if found != nil {
				return nil, fmt.Errorf(
					"ambiguous next-hop %s: matched devices %q and %q",
					nextHop,
					found.Name,
					device.Name,
				)
			}

			found = device
			break
		}
	}

	if found == nil {
		return nil, fmt.Errorf(
			"next-hop %s does not belong to any device",
			nextHop,
		)
	}

	return found, nil
}
