package metrics

//go:generate mockgen -destination=mocks_tunstats_test.go -package=$GOPACKAGE github.com/v1kt0r-ux/pr0tun/internal/metrics/tunstats VPNLooper,LinkLister
