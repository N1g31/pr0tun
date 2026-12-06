package custom

import (
	"context"
	"fmt"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/constants"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/vpn"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

// GetConnection gets the connection from the OpenVPN configuration file.
func (p *Provider) GetConnection(_ context.Context, selection settings.ServerSelection, _ bool) (
	connection models.Connection, err error,
) {
	switch selection.VPN {
	case vpn.OpenVPN:
		return getOpenVPNConnection(p.extractor, selection)
	case vpn.Wireguard, vpn.AmneziaWg:
		return getWireguardConnection(selection), nil
	default:
		return connection, fmt.Errorf("VPN type not supported for custom provider: %s", selection.VPN)
	}
}

func getOpenVPNConnection(extractor Extractor,
	selection settings.ServerSelection) (
	connection models.Connection, err error,
) {
	_, connection, err = extractor.Data(*selection.OpenVPN.ConfFile)
	if err != nil {
		return connection, fmt.Errorf("extracting connection: %w", err)
	}

	customPort := *selection.OpenVPN.CustomPort
	if customPort > 0 {
		connection.Port = customPort
	}

	// assume all custom provider servers support port forwarding
	connection.PortForward = true

	return connection, nil
}

func getWireguardConnection(selection settings.ServerSelection) (
	connection models.Connection,
) {
	connection = models.Connection{
		Type:        vpn.Wireguard,
		IP:          selection.Wireguard.EndpointIP,
		Port:        *selection.Wireguard.EndpointPort,
		Protocol:    constants.UDP,
		PubKey:      selection.Wireguard.PublicKey,
		PortForward: true, // assume all custom provider servers support port forwarding
	}
	return connection
}
