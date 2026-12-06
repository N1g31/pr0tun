package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/v1kt0r-ux/pr0tun/internal/constants"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
)

func Test_OpenVPNSelection_validate(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		provider   string
		protocol   string
		customPort uint16
		errMessage string
	}{
		"custom_udp_custom_port_any": {
			provider:   providers.Custom,
			customPort: 15021,
		},
		"protonvpn_udp_no_custom_port": {
			provider: providers.Protonvpn,
		},
		"protonvpn_tcp_no_custom_port": {
			provider: providers.Protonvpn,
			protocol: constants.TCP,
		},
		"protonvpn_udp_custom_port_1194": {
			provider:   providers.Protonvpn,
			customPort: 1194,
		},
		"protonvpn_udp_custom_port_5995": {
			provider:   providers.Protonvpn,
			customPort: 5995,
			errMessage: "custom endpoint port is not allowed",
		},
		"protonvpn_tcp_custom_port_5995": {
			provider:   providers.Protonvpn,
			protocol:   constants.TCP,
			customPort: 5995,
		},
		"protonvpn_tcp_custom_port_1194": {
			provider:   providers.Protonvpn,
			protocol:   constants.TCP,
			customPort: 1194,
			errMessage: "custom endpoint port is not allowed",
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			selection := OpenVPNSelection{}
			selection.setDefaults()
			if testCase.protocol != "" {
				selection.Protocol = testCase.protocol
			}
			selection.CustomPort = new(testCase.customPort)

			err := selection.validate(testCase.provider)

			if testCase.errMessage == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, testCase.errMessage)
			}
		})
	}
}
