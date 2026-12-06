package state

import (
	"context"
	"sync"

	"github.com/N1g31/pr0tun/internal/configuration/settings"
	"github.com/N1g31/pr0tun/internal/models"
)

func New(statusApplier StatusApplier,
	settings settings.HTTPProxy,
) *State {
	return &State{
		statusApplier: statusApplier,
		settings:      settings,
	}
}

type State struct {
	statusApplier StatusApplier
	settings      settings.HTTPProxy
	settingsMu    sync.RWMutex
}

type StatusApplier interface {
	ApplyStatus(ctx context.Context, status models.LoopStatus) (
		outcome string, err error)
}
