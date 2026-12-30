package preflight

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	HostPartitions = []string{
		"odm",
		"vendor",
		"product",
		"system_ext",
	}
	PortPartitions = []string{
		"product",
		"system_ext",
		"system",
		"mi_ext",
	}
)

type InputType string

const (
	InputPayload    InputType = "payload.bin"
	InputSuperRaw   InputType = "super.img (raw)"
	InputPartitions InputType = "partition images"
)

func ifExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("checking %s: %w", path, err)
	}

	return true, nil
}

func findPartitionImages(dir string, partitions []string) ([]string, error) {
	var images []string

	for _, partition := range partitions {
		found, err := ifExists(filepath.Join(dir, partition))
		if err != nil {
			return nil, err
		}

		if found {
			images = append(images, partition)
		}
	}

	return images, nil
}

func DetectInputType(dir string, partitions []string) (InputType, error) {
	var found []InputType

	hasPayload, err := ifExists(filepath.Join(dir, "payload.bin"))
	if err != nil {
		return "", err
	}
	if hasPayload {
		found = append(found, InputPayload)
	}

	hasSuper, err := ifExists(filepath.Join(dir, "super.img"))
	if err != nil {
		return "", err
	}
	if hasSuper {
		found = append(found, InputSuperRaw)
	}

	images, err := findPartitionImages(dir, partitions)
	if err != nil {
		return "", err
	}

	if len(images) > 0 {
		found = append(found, InputPartitions)
	}

	if len(found) == 0 {
		return "", errors.New("no payload.bin, super.img, or partition images found")
	}

	if len(found) > 1 {
		names := make([]string, len(found))
		for i, inputType := range found {
			names[i] = string(inputType)
		}

		return "", fmt.Errorf("more than one input found: %s", strings.Join(names, ", "))
	}

	return found[0], nil
}
