package storage

import (
	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings/validation"
	"github.com/v1kt0r-ux/pr0tun/internal/constants/providers"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

func (s *Storage) GetFilterChoices(provider string) models.FilterChoices {
	if provider == providers.Custom {
		return models.FilterChoices{}
	}

	s.mergedMutex.RLock()
	defer s.mergedMutex.RUnlock()

	serversObject := s.getMergedServersObject(provider)
	servers := serversObject.Servers
	return models.FilterChoices{
		Countries:  validation.ExtractCountries(servers),
		Categories: validation.ExtractCategories(servers),
		Regions:    validation.ExtractRegions(servers),
		Cities:     validation.ExtractCities(servers),
		ISPs:       validation.ExtractISPs(servers),
		Names:      validation.ExtractServerNames(servers),
		Hostnames:  validation.ExtractHostnames(servers),
	}
}
