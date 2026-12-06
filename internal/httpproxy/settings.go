package httpproxy

import (
	"context"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
)

func (l *Loop) GetSettings() (settings settings.HTTPProxy) {
	return l.state.GetSettings()
}

func (l *Loop) SetSettings(ctx context.Context, settings settings.HTTPProxy) (
	outcome string,
) {
	return l.state.SetSettings(ctx, settings)
}
