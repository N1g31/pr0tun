package api

import (
	"context"
	"net/netip"

	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

type Fetcher interface {
	String() string
	CanFetchAnyIP() bool
	Token() (token string)
	InfoFetcher
}

type InfoFetcher interface {
	FetchInfo(ctx context.Context, ip netip.Addr) (
		result models.PublicIP, err error)
}

type Warner interface {
	Warn(message string)
}
