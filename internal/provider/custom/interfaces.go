package custom

import "github.com/N1g31/pr0tun/internal/models"

type Extractor interface {
	Data(filepath string) (lines []string,
		connection models.Connection, err error)
}
