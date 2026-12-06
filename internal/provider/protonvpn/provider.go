package protonvpn

import (
	"net/http"

	"github.com/N1g31/pr0tun/internal/constants/providers"
	"github.com/N1g31/pr0tun/internal/provider/common"
	"github.com/N1g31/pr0tun/internal/provider/protonvpn/updater"
	"github.com/N1g31/pr0tun/internal/provider/utils"
)

type Provider struct {
	storage    common.Storage
	connPicker *utils.ConnectionPicker
	common.Fetcher
	internalToExternalPorts map[uint16]uint16
}

func New(storage common.Storage, client *http.Client, updaterWarner common.Warner,
	email, password, totpSecret, totpCode string,
) *Provider {
	return &Provider{
		storage:    storage,
		connPicker: utils.NewConnectionPicker(),
		Fetcher:    updater.New(client, updaterWarner, email, password, totpSecret, totpCode),
	}
}

func (p *Provider) Name() string {
	return providers.Protonvpn
}
