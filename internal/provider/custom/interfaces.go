package custom

import "github.com/v1kt0r-ux/pr0tun/internal/models"

type Extractor interface {
	Data(filepath string) (lines []string,
		connection models.Connection, err error)
}
