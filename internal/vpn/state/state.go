package state

import (
	"context"
	"sync"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

func New(statusApplier StatusApplier, vpn settings.VPN) *State {
	return &State{
		statusApplier: statusApplier,
		vpn:           vpn,
	}
}

type State struct {
	statusApplier StatusApplier

	vpn        settings.VPN
	settingsMu sync.RWMutex
}

type StatusApplier interface {
	ApplyStatus(ctx context.Context, status models.LoopStatus) (
		outcome string, err error)
}
