package state

import (
	"context"
	"sync"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

func New(statusApplier StatusApplier,
	settings settings.DNS,
	updateTicker chan<- struct{},
) *State {
	return &State{
		statusApplier: statusApplier,
		settings:      settings,
		updateTicker:  updateTicker,
	}
}

type State struct {
	statusApplier StatusApplier

	settings   settings.DNS
	settingsMu sync.RWMutex

	updateTicker chan<- struct{}
}

type StatusApplier interface {
	ApplyStatus(ctx context.Context, status models.LoopStatus) (
		outcome string, err error)
}
