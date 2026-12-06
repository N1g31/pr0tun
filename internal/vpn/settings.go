package vpn

import (
	"context"

	"github.com/N1g31/pr0tun/internal/configuration/settings"
)

func (l *Loop) GetSettings() (settings settings.VPN) {
	return l.state.GetSettings()
}

func (l *Loop) SetSettings(ctx context.Context,
	vpn settings.VPN) (
	outcome string,
) {
	return l.state.SetSettings(ctx, vpn)
}
