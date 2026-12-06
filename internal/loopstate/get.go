package loopstate

import "github.com/v1kt0r-ux/pr0tun/internal/models"

// GetStatus gets the status thread safely.
func (s *State) GetStatus() (status models.LoopStatus) {
	s.statusMu.RLock()
	defer s.statusMu.RUnlock()
	return s.status
}
