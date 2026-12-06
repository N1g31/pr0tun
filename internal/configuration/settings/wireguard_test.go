package settings

import (
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
)

func Test_Wireguard_validate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		settings      Wireguard
		vpnProvider   string
		ipv6Supported bool
		amneziawg     bool
		errMessage    string
	}{
		"valid_settings": {
			settings: Wireguard{
				PrivateKey:                  new(strings.Repeat("A", 43) + "="), // 32 bytes once base64 decoded
				PreSharedKey:                new(""),
				Addresses:                   []netip.Prefix{netip.MustParsePrefix("10.5.0.2/32")},
				AllowedIPs:                  []netip.Prefix{netip.MustParsePrefix("0.0.0.0/0")},
				PersistentKeepaliveInterval: new(time.Duration(0)),
				Interface:                   "wg0",
				Implementation:              "auto",
			},
			vpnProvider: providers.Protonvpn,
		},
		"private_key_not_set": {
			settings: Wireguard{
				PrivateKey: new(""),
			},
			vpnProvider: providers.Protonvpn,
			errMessage:  "private key is not set",
		},
		"private_key_invalid": {
			settings: Wireguard{
				PrivateKey: new(strings.Repeat("a", 64)), // 48 bytes once base64 decoded
			},
			vpnProvider: providers.Protonvpn,
			errMessage:  "private key is not valid: wgtypes: incorrect key size: 48",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := testCase.settings.validate(testCase.ipv6Supported, testCase.amneziawg)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, testCase.errMessage)
		})
	}
}

func Test_Wireguard_setDefaults(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		settings    Wireguard
		vpnProvider string
		expected    Wireguard
	}{
		"custom_user_addresses_kept": {
			settings: Wireguard{
				Addresses: []netip.Prefix{netip.MustParsePrefix("1.2.3.4/32")},
			},
			vpnProvider: providers.Custom,
			expected: Wireguard{
				PrivateKey:   new(""),
				PreSharedKey: new(""),
				Addresses:    []netip.Prefix{netip.MustParsePrefix("1.2.3.4/32")},
				AllowedIPs: []netip.Prefix{
					netip.MustParsePrefix("0.0.0.0/0"),
					netip.MustParsePrefix("::/0"),
				},
				Interface:                   "wg0",
				PersistentKeepaliveInterval: new(time.Duration(0)),
				MTU:                         new(uint32(0)),
				Implementation:              "auto",
				GSO:                         new(true),
			},
		},
		"protonvpn_default_addresses": {
			vpnProvider: providers.Protonvpn,
			expected: Wireguard{
				PrivateKey:   new(""),
				PreSharedKey: new(""),
				Addresses: []netip.Prefix{
					netip.MustParsePrefix("10.2.0.2/32"),
					netip.MustParsePrefix("2a07:b944::2:2/128"),
				},
				AllowedIPs: []netip.Prefix{
					netip.MustParsePrefix("0.0.0.0/0"),
					netip.MustParsePrefix("::/0"),
				},
				Interface:                   "wg0",
				PersistentKeepaliveInterval: new(time.Duration(0)),
				MTU:                         new(uint32(0)),
				Implementation:              "auto",
				GSO:                         new(true),
			},
		},
		"protonvpn_user_addresses_kept": {
			settings: Wireguard{
				Addresses: []netip.Prefix{netip.MustParsePrefix("1.2.3.4/32")},
			},
			vpnProvider: providers.Protonvpn,
			expected: Wireguard{
				PrivateKey:   new(""),
				PreSharedKey: new(""),
				Addresses:    []netip.Prefix{netip.MustParsePrefix("1.2.3.4/32")},
				AllowedIPs: []netip.Prefix{
					netip.MustParsePrefix("0.0.0.0/0"),
					netip.MustParsePrefix("::/0"),
				},
				Interface:                   "wg0",
				PersistentKeepaliveInterval: new(time.Duration(0)),
				MTU:                         new(uint32(0)),
				Implementation:              "auto",
				GSO:                         new(true),
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			settings := testCase.settings
			settings.setDefaults(testCase.vpnProvider)

			assert.Equal(t, testCase.expected, settings)
		})
	}
}
