package openvpn

import (
	"github.com/v1kt0r-ux/pr0tun/internal/constants/openvpn"
)

type Configurator struct {
	logger       Infoer
	cmder        CmdRunStarter
	configPath   string
	authFilePath string
	askPassPath  string
	puid, pgid   int
}

func New(logger Infoer, cmder CmdRunStarter,
	puid, pgid int,
) *Configurator {
	return &Configurator{
		logger:       logger,
		cmder:        cmder,
		configPath:   configPath,
		authFilePath: openvpn.AuthConf,
		askPassPath:  openvpn.AskPassPath,
		puid:         puid,
		pgid:         pgid,
	}
}
