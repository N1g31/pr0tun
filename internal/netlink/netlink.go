package netlink

import (
	"github.com/qdm12/log"
	"github.com/v1kt0r-ux/pr0tun/internal/mod"
)

type NetLink struct {
	debugLogger DebugLogger

	// Fixed state
	conntrackNetlink bool
}

func New(debugLogger DebugLogger) *NetLink {
	conntrackNetlink := mod.Probe("nf_conntrack_netlink") == nil
	return &NetLink{
		debugLogger:      debugLogger,
		conntrackNetlink: conntrackNetlink,
	}
}

func (n *NetLink) PatchLoggerLevel(level log.Level) {
	n.debugLogger.Patch(log.SetLevel(level))
}
