package vpn

import (
	"context"
	"fmt"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
	"github.com/v1kt0r-ux/pr0tun/internal/netlink"
	"github.com/v1kt0r-ux/pr0tun/internal/openvpn"
	"github.com/v1kt0r-ux/pr0tun/internal/provider"
	"github.com/v1kt0r-ux/pr0tun/internal/tun"
)

// setupOpenVPN sets OpenVPN up using the configurators and settings given.
// It returns the connection used and an error if it fails.
func setupOpenVPN(ctx context.Context, fw Firewall,
	openvpnConf OpenVPN, providerConf provider.Provider,
	settings settings.VPN, ipv6SupportLevel netlink.IPv6SupportLevel, starter Cmder,
	logger openvpn.Logger) (runner *openvpn.Runner, connection models.Connection, err error,
) {
	err = tun.Setup()
	if err != nil {
		return nil, models.Connection{}, fmt.Errorf("setting up tun device: %w", err)
	}

	ipv6Internet := ipv6SupportLevel == netlink.IPv6Internet
	connection, err = providerConf.GetConnection(ctx, settings.Provider.ServerSelection, ipv6Internet)
	if err != nil {
		return nil, models.Connection{}, fmt.Errorf("finding a valid server connection: %w", err)
	}

	lines := providerConf.OpenVPNConfig(connection, settings.OpenVPN, ipv6SupportLevel.IsSupported())

	if err := openvpnConf.WriteConfig(lines); err != nil {
		return nil, models.Connection{}, fmt.Errorf("writing configuration to file: %w", err)
	}

	if *settings.OpenVPN.User != "" {
		err := openvpnConf.WriteAuthFile(*settings.OpenVPN.User, *settings.OpenVPN.Password)
		if err != nil {
			return nil, models.Connection{}, fmt.Errorf("writing auth to file: %w", err)
		}
	}

	if *settings.OpenVPN.KeyPassphrase != "" {
		err := openvpnConf.WriteAskPassFile(*settings.OpenVPN.KeyPassphrase)
		if err != nil {
			return nil, models.Connection{}, fmt.Errorf("writing askpass file: %w", err)
		}
	}

	if err := fw.SetVPNConnection(ctx, connection, settings.OpenVPN.Interface); err != nil {
		return nil, models.Connection{}, fmt.Errorf("allowing VPN connection through firewall: %w", err)
	}

	runner = openvpn.NewRunner(settings.OpenVPN, starter, logger)

	return runner, connection, nil
}
