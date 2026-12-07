package engine

type ReachStatus uint8

const (
	ReachStatusUnknown ReachStatus = iota
	ReachStatusAllowed
	ReachStatusDenied
	ReachStatusUnreachable
)

type ReachResult struct {
	Status ReachStatus
	Path   []string
}

func (s ReachStatus) String() string {
	switch s {
	case ReachStatusAllowed:
		return "ALLOWED"
	case ReachStatusDenied:
		return "DENIED"
	case ReachStatusUnreachable:
		return "UNREACHABLE"
	default:
		return "UNKNOWN"
	}
}
