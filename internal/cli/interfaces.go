package cli

import "github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"

type Source interface {
	Read() (settings settings.Settings, err error)
	ReadHealth() (health settings.Health, err error)
	String() string
}
