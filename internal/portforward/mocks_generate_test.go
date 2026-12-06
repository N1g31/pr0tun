package portforward

//go:generate mockgen -destination=mocks_test.go -package=$GOPACKAGE . Routing,PortAllower,Logger,Service,PublicIPRefresher
//go:generate mockgen -destination=mocks_service_test.go -package=$GOPACKAGE github.com/v1kt0r-ux/pr0tun/internal/portforward/service PortForwarder
//go:generate mockgen -destination=mocks_local_test.go -package=$GOPACKAGE -source interfaces_local.go
