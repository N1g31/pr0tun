package protonvpn

import (
	"context"

	"github.com/N1g31/pr0tun/internal/configuration/settings"
	"github.com/N1g31/pr0tun/internal/models"
	"github.com/N1g31/pr0tun/internal/provider/utils"
)

func (p *Provider) GetConnection(ctx context.Context, selection settings.ServerSelection, ipv6Supported bool) (
	connection models.Connection, err error,
) {
	defaults := utils.NewConnectionDefaults(443, 1194, 51820) //nolint:mnd
	return utils.GetConnection(ctx, p.Name(),
		p.storage, selection, defaults, ipv6Supported, p.connPicker)
}
