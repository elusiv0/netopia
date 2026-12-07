package engine

import (
	"fmt"

	"github.com/elusiv0/netopia/internal/network"
)

func (e *Engine) Reach(packet network.Packet) (ReachResult, error) {
	sourceDevice, err := e.findSourceDevice(packet.Source)
	if err != nil {
		return ReachResult{}, fmt.Errorf("find source device: %w", err)
	}

	if sourceDevice == nil {
		return ReachResult{Status: ReachStatusUnreachable}, nil
	}

	visited := make(map[string]bool)

	return e.findPath(sourceDevice, packet, visited, nil), nil
}

func (e *Engine) findPath(
	device *network.Device,
	packet network.Packet,
	visited map[string]bool,
	path []string,
) ReachResult {
	if visited[device.Name] {
		return ReachResult{Status: ReachStatusUnreachable, Path: path}
	}

	visited[device.Name] = true
	defer delete(visited, device.Name)

	currentPath := append(append([]string(nil), path...), device.Name)

	// ACL is checked on every visited device.
	if !checkACL(device.ACL, packet) {
		return ReachResult{
			Status: ReachStatusDenied,
			Path:   currentPath,
		}
	}

	decisions := e.findRouteDecisions(device, packet.Destination)
	if len(decisions) == 0 {
		return ReachResult{
			Status: ReachStatusUnreachable,
		}
	}

	var deniedResult *ReachResult

	for _, decision := range decisions {
		// The destination belongs to a directly connected network.
		if decision.connected {
			return ReachResult{
				Status: ReachStatusAllowed,
				Path:   currentPath,
			}
		}

		nextDevice, err := e.resolveNextHop(device, decision.nextHop)
		if err != nil {
			// This route cannot be followed. Try another candidate.
			continue
		}

		result := e.findPath(nextDevice, packet, visited, currentPath)

		if result.Status == ReachStatusAllowed {
			return result
		}

		if result.Status == ReachStatusDenied && deniedResult == nil {
			denied := result
			deniedResult = &denied
		}
	}

	if deniedResult != nil {
		return *deniedResult
	}

	return ReachResult{
		Status: ReachStatusUnreachable,
	}
}
