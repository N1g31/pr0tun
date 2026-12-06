package settings

import (
	"fmt"
	"strings"

	"github.com/qdm12/gosettings"
	"github.com/qdm12/gosettings/reader"
	"github.com/qdm12/gosettings/validate"
	"github.com/qdm12/gotree"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/vpn"
)

// Provider contains settings specific to a VPN provider.
type Provider struct {
	// Name is the VPN service provider name.
	// It cannot be the empty string in the internal state.
	Name string `json:"name"`
	// ServerSelection is the settings to
	// select the VPN server.
	ServerSelection ServerSelection `json:"server_selection"`
	// PortForwarding is the settings about port forwarding.
	PortForwarding PortForwarding `json:"port_forwarding"`
	// AllowAPIWithoutVPN is true to allow API communication with the VPN
	// provider when the VPN is not connected yet, to get dynamic information
	// such as the default ports. It is off by default to keep no networking
	// possible outside of the VPN tunnel.
	AllowAPIWithoutVPN *bool `json:"allow_api_without_vpn"`
}

func (p *Provider) validate(vpnType string, filterChoicesGetter FilterChoicesGetter, warner Warner) (err error) {
	// Validate Name
	var validNames []string
	switch vpnType {
	case vpn.AmneziaWg:
		validNames = []string{providers.Custom}
	case vpn.OpenVPN:
		validNames = providers.AllWithCustom()
	case vpn.Wireguard:
		validNames = []string{
			providers.Custom,
			providers.Protonvpn,
		}
	}
	if err = validate.IsOneOf(p.Name, validNames...); err != nil {
		return fmt.Errorf("VPN provider name is not valid for %s: %w", vpnType, err)
	}

	err = p.ServerSelection.validate(p.Name, filterChoicesGetter, warner)
	if err != nil {
		return fmt.Errorf("server selection: %w", err)
	}

	err = p.PortForwarding.Validate(p.Name)
	if err != nil {
		return fmt.Errorf("port forwarding: %w", err)
	}

	return nil
}

func (p *Provider) copy() (copied Provider) {
	return Provider{
		Name:               p.Name,
		ServerSelection:    p.ServerSelection.copy(),
		PortForwarding:     p.PortForwarding.Copy(),
		AllowAPIWithoutVPN: gosettings.CopyPointer(p.AllowAPIWithoutVPN),
	}
}

func (p *Provider) overrideWith(other Provider) {
	p.Name = gosettings.OverrideWithComparable(p.Name, other.Name)
	p.ServerSelection.overrideWith(other.ServerSelection)
	p.PortForwarding.OverrideWith(other.PortForwarding)
	p.AllowAPIWithoutVPN = gosettings.OverrideWithPointer(p.AllowAPIWithoutVPN, other.AllowAPIWithoutVPN)
}

func (p *Provider) setDefaults() {
	p.Name = gosettings.DefaultComparable(p.Name, providers.Protonvpn)
	p.PortForwarding.setDefaults()
	p.ServerSelection.setDefaults(p.Name, *p.PortForwarding.Enabled)
	p.AllowAPIWithoutVPN = gosettings.DefaultPointer(p.AllowAPIWithoutVPN, false)
}

func (p Provider) String() string {
	return p.toLinesNode().String()
}

func (p Provider) toLinesNode() (node *gotree.Node) {
	node = gotree.New("VPN provider settings:")
	node.Appendf("Name: %s", p.Name)
	node.AppendNode(p.ServerSelection.toLinesNode())
	node.AppendNode(p.PortForwarding.toLinesNode())
	if *p.AllowAPIWithoutVPN {
		node.Append("Allow API without VPN: yes")
	}
	return node
}

func (p *Provider) read(r *reader.Reader, vpnType string) (err error) {
	p.Name = readVPNServiceProvider(r, vpnType)

	err = p.ServerSelection.read(r, vpnType)
	if err != nil {
		return fmt.Errorf("server selection: %w", err)
	}

	err = p.PortForwarding.read(r)
	if err != nil {
		return fmt.Errorf("port forwarding: %w", err)
	}

	p.AllowAPIWithoutVPN, err = r.BoolPtr("ALLOW_API_WITHOUT_VPN")
	if err != nil {
		return err
	}

	return nil
}

func readVPNServiceProvider(r *reader.Reader, vpnType string) (vpnProvider string) {
	vpnProvider = r.String("VPN_SERVICE_PROVIDER", reader.RetroKeys("VPNSP"))
	if vpnProvider == "" {
		if vpnType != vpn.Wireguard && r.Get("OPENVPN_CUSTOM_CONFIG") != nil {
			// retro compatibility
			return providers.Custom
		}
		return ""
	}

	return strings.ToLower(vpnProvider)
}
