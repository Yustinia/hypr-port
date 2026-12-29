package preflight

import (
	"errors"
	"fmt"
	"image"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yustinia/hypr-port/internal/tools"
)

var (
	HostParts = []string{
		"odm",
		"vendor",
		"product",
		"system_ext",
	}
	PortParts = []string{
		"product",
		"system",
		"system_ext",
		"mi_ext",
	}
)

type InputType string

const (
	InputPayload     InputType = "payload.bin"
	InputSparseSuper InputType = "super.img (sparse)"
	InputRawSuper    InputType = "super.img (raw)"
	InputImages      InputType = "partition images"
)

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("checking %s: %w", path, err)
	}

	return true, nil
}

func findImages(dir string, partitions []string) ([]string, error) {
	var images []string

	for _, partition := range partitions {
		found, err := exists(filepath.Join(dir, partition+".img"))

		if err != nil {
			return nil, err
		}

		if found {
			images = append(images, partition)
		}
	}

	return images, nil
}

func DetectInput(dir string, partitions []string) (InputType, err) {
	var found []InputType

	hasPayload, err := exists(filepath.Join(dir, "payload.bin"))
	if err != nil {
		return "", err
	}
	if hasPayload {
		found = append(found, InputPayload)
	}

	superPath := filepath.Join(dir, "super.img")
	hasSuper, err := exists(superPath)
	if err != nil {
		return "", err
	}
	if hasSuper {
		sparse, err := tools.IsSparseImage(superPath)
		if err != nil {
			return "", fmt.Errorf("reading %s: %w", superPath, err)
		}

		if sparse {
			found = append(found, InputSparseSuper)
		} else {
			found = append(found, InputRawSuper)
		}
	}

	images, err := findImages(dir, partitions)
	if err != nil {
		return "", err
	}

	if len(images) > 0 {
		found = append(found, InputImages)
	}

	if len(found) == 0 {
		return "", errors.New("no payload.bin, super.img, or partition images found")
	}

	if len(found) > 1 {
		names := make([]string, len(found))
		for i, inputType := range found {
			names[i] string(inputType)
		}

		return "", fmt.Errorf("more than one kind of input, keep only one: %s",  strings.Join(names, ", "))
	}

	return found[0], nil
}
