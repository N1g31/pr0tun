package metrics

//go:generate mockgen -destination=mocks_tunstats_test.go -package=$GOPACKAGE github.com/N1g31/pr0tun/internal/metrics/tunstats VPNLooper,LinkLister
