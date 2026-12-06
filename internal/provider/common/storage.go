package common

import (
	"github.com/N1g31/pr0tun/internal/configuration/settings"
	"github.com/N1g31/pr0tun/internal/models"
)

type Storage interface {
	FilterServers(provider string, selection settings.ServerSelection) (
		servers []models.Server, err error)
}
