package constants

import (
	"github.com/v1kt0r-ux/pr0tun/internal/models"
)

const (
	Starting  models.LoopStatus = "starting"
	Running   models.LoopStatus = "running"
	Stopping  models.LoopStatus = "stopping"
	Stopped   models.LoopStatus = "stopped"
	Crashed   models.LoopStatus = "crashed"
	Completed models.LoopStatus = "completed"
)
