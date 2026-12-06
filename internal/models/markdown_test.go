package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/vpn"
)

func Test_Servers_ToMarkdown(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		provider   string
		servers    Servers
		formatted  string
		errMessage string
	}{
		"unsupported_provider": {
			provider:   "unsupported",
			errMessage: "getting markdown headers: markdown headers not defined: for unsupported",
		},
		providers.Protonvpn: {
			provider: providers.Protonvpn,
			servers: Servers{
				Servers: []Server{
					{Country: "a", Region: "b", City: "c", Hostname: "xa", VPN: vpn.OpenVPN, Free: true},
					{Country: "d", Region: "e", City: "f", Hostname: "xb", VPN: vpn.Wireguard, PortForward: true},
				},
			},
			formatted: "| Country | Region | City | Hostname | VPN | Free | Port forwarding | Secure | Tor |\n" +
				"| --- | --- | --- | --- | --- | --- | --- | --- | --- |\n" +
				"| a | b | c | `xa` | openvpn | ✅ | ❌ |  |  |\n" +
				"| d | e | f | `xb` | wireguard | ❌ | ✅ |  |  |\n",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			markdown, err := testCase.servers.toMarkdown(testCase.provider)

			assert.Equal(t, testCase.formatted, markdown)
			if testCase.errMessage != "" {
				assert.EqualError(t, err, testCase.errMessage)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
