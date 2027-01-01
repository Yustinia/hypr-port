package fsck

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/wrapper"
)

type Config struct {
	ImageDirectory string
	Partitions     []string
}

// Fsck repairs and then verifies each partition image, stopping at the first failure.
func Fsck(binary string, config Config) error {
	for _, partition := range config.Partitions {
		image := filepath.Join(config.ImageDirectory, partition+".img")

		if _, err := os.Stat(image); err != nil {
			return fmt.Errorf("checking %s: %w", image, err)
		}

		imageConfig := wrapper.ConfigE2fsck{Image: image}

		log.Printf("repairing %s", image)

		if err := wrapper.RepairE2fsck(binary, imageConfig); err != nil {
			return fmt.Errorf("repairing %s: %w", image, err)
		}

		log.Printf("verifying %s", image)

		if err := wrapper.VerifyE2fsck(binary, imageConfig); err != nil {
			return fmt.Errorf("verifying %s: %w", image, err)
		}
	}

	return nil
}
