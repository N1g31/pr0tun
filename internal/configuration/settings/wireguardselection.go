package settings

import (
	"errors"
	"fmt"
	"net/netip"

	"github.com/qdm12/gosettings"
	"github.com/qdm12/gosettings/reader"
	"github.com/qdm12/gotree"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type WireguardSelection struct {
	// EndpointIP is the server endpoint IP address.
	// It is notably required with the custom provider.
	// Otherwise it overrides any IP address from the picked
	// built-in server connection. To indicate it should
	// not be used, it should be set to [netip.IPv4Unspecified].
	// It can never be the zero value in the internal state.
	EndpointIP netip.Addr `json:"endpoint_ip"`
	// EndpointPort is a the server port to use for the VPN server.
	// It is compulsory for the custom provider and cannot be
	// set for other providers. It cannot be nil in the internal
	// state.
	EndpointPort *uint16 `json:"endpoint_port"`
	// PublicKey is the server public key.
	// It is only used with VPN providers generating Wireguard
	// configurations specific to each server and user.
	PublicKey string `json:"public_key"`
}

// Validate validates WireguardSelection settings.
// It should only be ran if the VPN type chosen is Wireguard.
func (w WireguardSelection) validate(vpnProvider string) (err error) {
	switch vpnProvider {
	case providers.Custom:
		switch {
		case !w.EndpointIP.IsValid() || w.EndpointIP.IsUnspecified():
			return errors.New("endpoint IP is not set")
		case *w.EndpointPort == 0:
			return errors.New("endpoint port is not set")
		case w.PublicKey == "":
			return errors.New("public key is not set")
		}
	case providers.Protonvpn:
		// endpoint IP addresses are baked in
		if *w.EndpointPort != 0 {
			return errors.New("endpoint port is set")
		}
	default: // Providers not supporting Wireguard
	}

	if w.PublicKey != "" {
		_, err := wgtypes.ParseKey(w.PublicKey)
		if err != nil {
			return fmt.Errorf("public key is not valid: %s: %s", w.PublicKey, err)
		}
	}

	return nil
}

func (w *WireguardSelection) copy() (copied WireguardSelection) {
	return WireguardSelection{
		EndpointIP:   w.EndpointIP,
		EndpointPort: gosettings.CopyPointer(w.EndpointPort),
		PublicKey:    w.PublicKey,
	}
}

func (w *WireguardSelection) overrideWith(other WireguardSelection) {
	w.EndpointIP = gosettings.OverrideWithValidator(w.EndpointIP, other.EndpointIP)
	w.EndpointPort = gosettings.OverrideWithPointer(w.EndpointPort, other.EndpointPort)
	w.PublicKey = gosettings.OverrideWithComparable(w.PublicKey, other.PublicKey)
}

func (w *WireguardSelection) setDefaults() {
	w.EndpointIP = gosettings.DefaultValidator(w.EndpointIP, netip.IPv4Unspecified())
	w.EndpointPort = gosettings.DefaultPointer(w.EndpointPort, 0)
}

func (w WireguardSelection) String() string {
	return w.toLinesNode().String()
}

func (w WireguardSelection) toLinesNode() (node *gotree.Node) {
	node = gotree.New("Wireguard selection settings:")

	if !w.EndpointIP.IsUnspecified() {
		node.Appendf("Endpoint IP address: %s", w.EndpointIP)
	}

	if *w.EndpointPort != 0 {
		node.Appendf("Endpoint port: %d", *w.EndpointPort)
	}

	if w.PublicKey != "" {
		node.Appendf("Server public key: %s", w.PublicKey)
	}

	return node
}

func (w *WireguardSelection) read(r *reader.Reader, amneziaWG bool) (err error) {
	prefix := "WIREGUARD"
	if amneziaWG {
		prefix = "AMNEZIAWG"
	}
	w.EndpointIP, err = r.NetipAddr(prefix+"_ENDPOINT_IP", reader.RetroKeys("VPN_ENDPOINT_IP"))
	if err != nil {
		return fmt.Errorf("%w - note this MUST be an IP address, "+
			"see https://github.com/qdm12/gluetun/issues/788", err)
	}

	w.EndpointPort, err = r.Uint16Ptr(prefix+"_ENDPOINT_PORT", reader.RetroKeys("VPN_ENDPOINT_PORT"))
	if err != nil {
		return err
	}

	w.PublicKey = r.String(prefix+"_PUBLIC_KEY", reader.ForceLowercase(false))
	return nil
}
