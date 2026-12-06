package settings

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/qdm12/gosettings"
	"github.com/qdm12/gosettings/reader"
	"github.com/qdm12/gosettings/validate"
	"github.com/qdm12/gotree"
	"github.com/v1kt0r-ux/pr0tun/internal/constants"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
)

type OpenVPNSelection struct {
	// ConfFile is the custom configuration file path.
	// It can be set to an empty string to indicate to
	// NOT use a custom configuration file.
	// It cannot be nil in the internal state.
	ConfFile *string `json:"config_file_path"`
	// Protocol is the OpenVPN network protocol to use,
	// and can be udp or tcp. It cannot be the empty string
	// in the internal state.
	Protocol string `json:"protocol"`
	// EndpointIP is the server endpoint IP address.
	// If set, it overrides any IP address from the picked
	// built-in server connection. To indicate it should
	// not be used, it should be set to [netip.IPv4Unspecified].
	// It can never be the zero value in the internal state.
	EndpointIP netip.Addr `json:"endpoint_ip"`
	// CustomPort is the OpenVPN server endpoint port.
	// It can be set to 0 to indicate no custom port should
	// be used. It cannot be nil in the internal state.
	CustomPort *uint16 `json:"custom_port"`
}

func (o OpenVPNSelection) validate(vpnProvider string) (err error) {
	// Validate ConfFile
	if confFile := *o.ConfFile; confFile != "" {
		err := validate.FileExists(confFile)
		if err != nil {
			return fmt.Errorf("configuration file: %w", err)
		}
	}

	err = validate.IsOneOf(o.Protocol, constants.UDP, constants.TCP)
	if err != nil {
		return fmt.Errorf("network protocol: %w", err)
	}

	// Validate CustomPort
	if *o.CustomPort != 0 && vpnProvider == providers.Protonvpn {
		allowedTCP := []uint16{443, 5995, 8443}
		allowedUDP := []uint16{80, 443, 1194, 4569, 5060, 51820}
		allowedPorts := allowedUDP
		if o.Protocol == constants.TCP {
			allowedPorts = allowedTCP
		}
		err = validate.IsOneOf(*o.CustomPort, allowedPorts...)
		if err != nil {
			return fmt.Errorf("custom endpoint port is not allowed: for VPN service provider %s: %w", vpnProvider, err)
		}
	}

	return nil
}

func (o *OpenVPNSelection) copy() (copied OpenVPNSelection) {
	return OpenVPNSelection{
		ConfFile:   gosettings.CopyPointer(o.ConfFile),
		Protocol:   o.Protocol,
		EndpointIP: o.EndpointIP,
		CustomPort: gosettings.CopyPointer(o.CustomPort),
	}
}

func (o *OpenVPNSelection) overrideWith(other OpenVPNSelection) {
	o.ConfFile = gosettings.OverrideWithPointer(o.ConfFile, other.ConfFile)
	o.Protocol = gosettings.OverrideWithComparable(o.Protocol, other.Protocol)
	o.CustomPort = gosettings.OverrideWithPointer(o.CustomPort, other.CustomPort)
	o.EndpointIP = gosettings.OverrideWithValidator(o.EndpointIP, other.EndpointIP)
}

func (o *OpenVPNSelection) setDefaults() {
	o.ConfFile = gosettings.DefaultPointer(o.ConfFile, "")
	o.Protocol = gosettings.DefaultComparable(o.Protocol, constants.UDP)
	o.EndpointIP = gosettings.DefaultValidator(o.EndpointIP, netip.IPv4Unspecified())
	o.CustomPort = gosettings.DefaultPointer(o.CustomPort, 0)
}

func (o OpenVPNSelection) String() string {
	return o.toLinesNode().String()
}

func (o OpenVPNSelection) toLinesNode() (node *gotree.Node) {
	node = gotree.New("OpenVPN server selection settings:")
	node.Appendf("Protocol: %s", strings.ToUpper(o.Protocol))

	if !o.EndpointIP.IsUnspecified() {
		node.Appendf("Endpoint IP address: %s", o.EndpointIP)
	}

	if *o.CustomPort != 0 {
		node.Appendf("Custom port: %d", *o.CustomPort)
	}

	if *o.ConfFile != "" {
		node.Appendf("Custom configuration file: %s", *o.ConfFile)
	}

	return node
}

func (o *OpenVPNSelection) read(r *reader.Reader) (err error) {
	o.ConfFile = r.Get("OPENVPN_CUSTOM_CONFIG", reader.ForceLowercase(false))

	o.Protocol = r.String("OPENVPN_PROTOCOL", reader.RetroKeys("PROTOCOL"))

	o.EndpointIP, err = r.NetipAddr("OPENVPN_ENDPOINT_IP",
		reader.RetroKeys("OPENVPN_TARGET_IP", "VPN_ENDPOINT_IP"))
	if err != nil {
		return err
	}

	o.CustomPort, err = r.Uint16Ptr("OPENVPN_ENDPOINT_PORT",
		reader.RetroKeys("PORT", "OPENVPN_PORT", "VPN_ENDPOINT_PORT"))
	if err != nil {
		return err
	}

	return nil
}
