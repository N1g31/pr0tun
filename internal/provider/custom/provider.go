package custom

import (
	"github.com/N1g31/pr0tun/internal/constants/providers"
	"github.com/N1g31/pr0tun/internal/provider/common"
	"github.com/N1g31/pr0tun/internal/provider/utils"
)

type Provider struct {
	extractor Extractor
	common.Fetcher
}

func New(extractor Extractor) *Provider {
	return &Provider{
		extractor: extractor,
		Fetcher:   utils.NewNoFetcher(providers.Custom),
	}
}

func (p *Provider) Name() string {
	return providers.Custom
}
