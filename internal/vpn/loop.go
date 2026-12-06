package vpn

import (
	"net/http"
	"time"

	"github.com/qdm12/log"
	"github.com/v1kt0r-ux/pr0tun/internal/configuration/settings"
	"github.com/v1kt0r-ux/pr0tun/internal/constants"
	"github.com/v1kt0r-ux/pr0tun/internal/loopstate"
	"github.com/v1kt0r-ux/pr0tun/internal/models"
	"github.com/v1kt0r-ux/pr0tun/internal/netlink"
	"github.com/v1kt0r-ux/pr0tun/internal/vpn/state"
)

type Loop struct {
	statusManager  *loopstate.State
	state          *state.State
	providers      Providers
	storage        Storage
	healthSettings settings.Health
	healthChecker  HealthChecker
	healthServer   HealthServer
	// Fixed parameters
	buildInfo        models.BuildInformation
	versionInfo      bool
	ipv6SupportLevel netlink.IPv6SupportLevel
	vpnInputPorts    []uint16 // TODO make changeable through stateful firewall
	// Configurators
	openvpnConf OpenVPN
	netLinker   NetLinker
	fw          Firewall
	routing     Routing
	portForward PortForward
	publicip    PublicIPLoop
	dnsLooper   DNSLoop
	boringPoll  Service
	// Other objects
	cmder  Cmder // for OpenVPN and up/down commands
	logger log.LoggerInterface
	client *http.Client
	// Internal channels and values
	stop        <-chan struct{}
	stopped     chan<- struct{}
	start       <-chan struct{}
	running     chan<- models.LoopStatus
	userTrigger bool
	healthDone  <-chan struct{}
	// Internal constant values
	backoffTime time.Duration
}

const (
	defaultBackoffTime = 15 * time.Second
)

func NewLoop(vpnSettings settings.VPN, ipv6SupportLevel netlink.IPv6SupportLevel, vpnInputPorts []uint16,
	providers Providers, storage Storage, boringPoll Service,
	healthSettings settings.Health, healthChecker HealthChecker, healthServer HealthServer,
	openvpnConf OpenVPN, netLinker NetLinker, fw Firewall, routing Routing,
	portForward PortForward, cmder Cmder,
	publicip PublicIPLoop, dnsLooper DNSLoop,
	logger log.LoggerInterface, client *http.Client,
	buildInfo models.BuildInformation, versionInfo bool,
) *Loop {
	start := make(chan struct{})
	running := make(chan models.LoopStatus)
	stop := make(chan struct{})
	stopped := make(chan struct{})

	statusManager := loopstate.New(constants.Stopped, start, running, stop, stopped)
	state := state.New(statusManager, vpnSettings)

	// Initialize healthDone channel to a closed channel so that the first time
	// we call <-l.healthDone it does not block
	healthDone := make(chan struct{})
	close(healthDone)

	return &Loop{
		statusManager:    statusManager,
		state:            state,
		providers:        providers,
		storage:          storage,
		healthSettings:   healthSettings,
		healthChecker:    healthChecker,
		healthServer:     healthServer,
		buildInfo:        buildInfo,
		versionInfo:      versionInfo,
		ipv6SupportLevel: ipv6SupportLevel,
		vpnInputPorts:    vpnInputPorts,
		boringPoll:       boringPoll,
		openvpnConf:      openvpnConf,
		netLinker:        netLinker,
		fw:               fw,
		routing:          routing,
		portForward:      portForward,
		publicip:         publicip,
		dnsLooper:        dnsLooper,
		cmder:            cmder,
		logger:           logger,
		client:           client,
		start:            start,
		running:          running,
		stop:             stop,
		stopped:          stopped,
		userTrigger:      true,
		healthDone:       healthDone,
		backoffTime:      defaultBackoffTime,
	}
}
