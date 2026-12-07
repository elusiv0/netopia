package network

type Device struct {
	Name       string
	Interfaces []Interface
	Routes     []Route
	ACL        []ACLRule
}
