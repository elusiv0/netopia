package network

import "fmt"

type Action uint8

const (
	ActionUnknown Action = iota
	ActionAllow
	ActionDeny
)

func ParseAction(value string) (Action, error) {
	switch value {
	case "allow":
		return ActionAllow, nil
	case "deny":
		return ActionDeny, nil
	default:
		return ActionUnknown, fmt.Errorf("unknown action %q", value)
	}
}

func (a Action) String() string {
	switch a {
	case ActionAllow:
		return "allow"
	case ActionDeny:
		return "deny"
	default:
		return "unknown"
	}
}
