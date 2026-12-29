package preflight

import (
	"fmt"
	"slices"
	"strings"
)


func CheckImages(dir string, partitions []string) error  {
	images, err := findImages(dir, partitions)
	if err != nil {
		returne err
	}

	var missing []string

	for _, partition := range partitions {
		if !slices.Contains(images, partition) {
			missing = append(missing,partition+".img")
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing images: %s", strings.Join(missing, ", "))
	}

	return nil
}
