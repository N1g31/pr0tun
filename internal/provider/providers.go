package provider

import (
	"fmt"
	"net/http"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
	"github.com/v1kt0r-ux/pr0tun/internal/provider/common"
	"github.com/v1kt0r-ux/pr0tun/internal/provider/custom"
	"github.com/v1kt0r-ux/pr0tun/internal/provider/protonvpn"
)

type Providers struct {
	providerNameToProvider map[string]Provider
}

type Storage interface {
	FilterServers(provider string, selection settings.ServerSelection) (
		servers []models.Server, err error)
}

type Extractor interface {
	Data(filepath string) (lines []string,
		connection models.Connection, err error)
}

func NewProviders(storage Storage, updaterWarner common.Warner, client *http.Client,
	extractor custom.Extractor, credentials settings.Updater,
) *Providers {
	providerNameToProvider := map[string]Provider{
		providers.Custom:    custom.New(extractor),
		providers.Protonvpn: protonvpn.New(storage, client, updaterWarner, *credentials.ProtonEmail, *credentials.ProtonPassword, *credentials.ProtonTOTPSecret, *credentials.ProtonTOTPCode), //nolint:lll
	}

	targetLength := len(providers.AllWithCustom())
	if len(providerNameToProvider) != targetLength {
		// Programming sanity check
		panic(fmt.Sprintf("invalid number of providers, expected %d but got %d",
			targetLength, len(providerNameToProvider)))
	}

	return &Providers{
		providerNameToProvider: providerNameToProvider,
	}
}

func (p *Providers) Get(providerName string) (provider Provider) { //nolint:ireturn
	provider, ok := p.providerNameToProvider[providerName]
	if !ok {
		panic(fmt.Sprintf("provider %q not found", providerName))
	}
	return provider
}
