package utils

import (
	"net/http"
	"net/netip"
)

// PortForwardObjects contains fields that may or may not need to be set
// depending on the port forwarding provider code.
type PortForwardObjects struct {
	// Logger is a logger, used by ProtonVPN.
	Logger Logger
	// Gateway is the VPN gateway IP address, used by ProtonVPN.
	Gateway netip.Addr
	// InternalIP is the VPN internal IP address assigned.
	InternalIP netip.Addr
	// Client is an HTTP client to query the VPN gateway.
	Client *http.Client
	// CanPortForward is used by ProtonVPN for port forwarding.
	CanPortForward bool
	// PortsCount is used by ProtonVPN for port forwarding.
	PortsCount uint16
}

type Routing interface {
	VPNLocalGatewayIP(vpnInterface string) (gateway netip.Addr, err error)
}
