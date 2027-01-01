package resize

import (
	"fmt"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/wrapper"
)

type Config struct {
	ImageDirectory string
	Partitions     []string
}

func Resize(binary string, config Config) error {
	for _, partition := range config.Partitions {
		image := filepath.Join(config.ImageDirectory, partition+".img")

		if err := wrapper.ResizeMinimum(binary, wrapper.ConfigResize2fs{
			Image: image,
		}); err != nil {
			return fmt.Errorf("resizing %s: %w", image, err)
		}
	}

	return nil
}
