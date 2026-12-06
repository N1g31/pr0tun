package server

import (
	"context"

	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

type VPNLooper interface {
	GetStatus() (status models.LoopStatus)
	ApplyStatus(ctx context.Context, status models.LoopStatus) (
		outcome string, err error)
	GetSettings() (settings settings.VPN)
	SetSettings(ctx context.Context, settings settings.VPN) (outcome string)
}

type DNSLoop interface {
	ApplyStatus(ctx context.Context, status models.LoopStatus) (
		outcome string, err error)
	GetStatus() (status models.LoopStatus)
}

type PortForwarding interface {
	GetPortsForwarded() (ports []uint16)
	SetPortsForwarded(ports []uint16) (err error)
}

type PublicIPLoop interface {
	GetData() (data models.PublicIP)
}

type Storage interface {
	GetFilterChoices(provider string) models.FilterChoices
}
