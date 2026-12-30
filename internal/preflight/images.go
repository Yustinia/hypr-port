package preflight

import (
	"fmt"
	"slices"
	"strings"
)

func CheckMissingImages(dir string, partitions []string) error {
	images, err := findPartitionImages(dir, partitions)
	if err != nil {
		return err
	}

	var missingImages []string
	for _, partition := range partitions {
		if !slices.Contains(images, partition) {
			missingImages = append(missingImages, partition+".img")
		}
	}

	if len(missingImages) > 0 {
		return fmt.Errorf("missing images: %s", strings.Join(missingImages, ", "))
	}

	return nil
}
