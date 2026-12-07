package config

import (
	"bufio"
	"fmt"
	"io"
	"net/netip"
	"strconv"
	"strings"

	"github.com/elusiv0/netopia/internal/network"
)

func Parse(r io.Reader) ([]network.Device, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	var devices []network.Device
	var current *network.Device

	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())

		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}

		key, value, found := strings.Cut(text, ":")
		if !found {
			return nil, fmt.Errorf("line %d: invalid directive", line)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		switch key {
		case "device":
			if value == "" {
				return nil, fmt.Errorf("line %d: device name is empty", line)
			}

			if len(strings.Fields(value)) != 1 {
				return nil, fmt.Errorf("line %d: invalid device name %q", line, value)
			}

			devices = append(devices, network.Device{
				Name: value,
			})

			current = &devices[len(devices)-1]

		case "interface":
			if current == nil {
				return nil, fmt.Errorf("line %d: interface declared before device", line)
			}

			if err := parseInterface(current, value); err != nil {
				return nil, fmt.Errorf("line %d: parse interface: %w", line, err)
			}

		case "route":
			if current == nil {
				return nil, fmt.Errorf("line %d: route declared before device", line)
			}

			if err := parseRoute(current, value); err != nil {
				return nil, fmt.Errorf("line %d: parse route: %w", line, err)
			}

		case "acl":
			if current == nil {
				return nil, fmt.Errorf("line %d: ACL declared before device", line)
			}

			if err := parseACL(current, value); err != nil {
				return nil, fmt.Errorf("line %d: parse ACL: %w", line, err)
			}

		default:
			return nil, fmt.Errorf("line %d: unknown directive %q", line, key)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	return devices, nil
}

func parseInterface(device *network.Device, value string) error {
	fields := strings.Fields(value)
	if len(fields) != 2 {
		return fmt.Errorf("expected interface name and address")
	}

	address, err := netip.ParsePrefix(fields[1])
	if err != nil {
		return fmt.Errorf("invalid interface address %q: %w", fields[1], err)
	}

	if !address.Addr().Is4() {
		return fmt.Errorf("only IPv4 addresses are supported")
	}

	device.Interfaces = append(device.Interfaces, network.Interface{
		Name:    fields[0],
		Address: address,
	})

	return nil
}

func parseRoute(device *network.Device, value string) error {
	fields := strings.Fields(value)
	if len(fields) != 3 || fields[1] != "via" {
		return fmt.Errorf("expected destination via next-hop")
	}

	destination, err := netip.ParsePrefix(fields[0])
	if err != nil {
		return fmt.Errorf("invalid destination prefix %q: %w", fields[0], err)
	}

	if !destination.Addr().Is4() {
		return fmt.Errorf("only IPv4 routes are supported")
	}

	nextHop, err := netip.ParseAddr(fields[2])
	if err != nil {
		return fmt.Errorf("invalid next-hop address %q: %w", fields[2], err)
	}

	if !nextHop.Is4() {
		return fmt.Errorf("only IPv4 next-hop addresses are supported")
	}

	device.Routes = append(device.Routes, network.Route{
		Destination: destination.Masked(),
		NextHop:     nextHop,
	})

	return nil
}

func parseACL(device *network.Device, value string) error {
	fields := strings.Fields(value)

	if len(fields) != 5 && len(fields) != 7 {
		return fmt.Errorf("expected action protocol source -> destination [port number]")
	}

	if fields[3] != "->" {
		return fmt.Errorf("expected -> between source and destination")
	}

	action, err := network.ParseAction(strings.ToLower(fields[0]))
	if err != nil {
		return err
	}

	protocol, err := network.ParseProtocol(strings.ToLower(fields[1]))
	if err != nil {
		return err
	}

	source, err := parseACLPrefix(fields[2])
	if err != nil {
		return fmt.Errorf("invalid source: %w", err)
	}

	destination, err := parseACLPrefix(fields[4])
	if err != nil {
		return fmt.Errorf("invalid destination: %w", err)
	}

	var port uint16

	if len(fields) == 7 {
		if fields[5] != "port" {
			return fmt.Errorf("expected port keyword")
		}

		portValue, err := strconv.ParseUint(fields[6], 10, 16)
		if err != nil || portValue == 0 {
			return fmt.Errorf("invalid port %q", fields[6])
		}

		port = uint16(portValue)
	}

	device.ACL = append(device.ACL, network.ACLRule{
		Action:      action,
		Protocol:    protocol,
		Source:      source,
		Destination: destination,
		Port:        port,
	})

	return nil
}

func parseACLPrefix(value string) (netip.Prefix, error) {
	if value == "any" {
		return netip.MustParsePrefix("0.0.0.0/0"), nil
	}

	prefix, err := netip.ParsePrefix(value)
	if err != nil {
		return netip.Prefix{}, err
	}

	if !prefix.Addr().Is4() {
		return netip.Prefix{}, fmt.Errorf("only IPv4 prefixes are supported")
	}

	return prefix.Masked(), nil
}
