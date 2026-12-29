package preflight

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

// splitSuperImages returns the split chunks super.img.0, super.img.1, ...
// in dir, ordered by their number. It returns nil if there are none.
func splitSuperImages(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}

	var numbers []int

	for _, entry := range entries {
		suffix, ok := strings.CutPrefix(entry.Name(), "super.img.")
		if !ok {
			continue
		}

		// Other suffixes, such as super.img.bak, are not chunks.
		number, err := strconv.Atoi(suffix)
		if err != nil || strconv.Itoa(number) != suffix || number < 0 {
			continue
		}

		numbers = append(numbers, number)
	}

	// ReadDir sorts by name, which would put 10 before 2.
	slices.Sort(numbers)

	var images []string

	for index, number := range numbers {
		if number != index {
			return nil, fmt.Errorf("missing split image: super.img.%d", index)
		}

		images = append(images, filepath.Join(dir, "super.img."+strconv.Itoa(number)))
	}

	return images, nil
}

// SparseSuperImages returns the files that make up the sparse super image in
// dir, in the order simg2img expects them: either super.img alone, or the
// split chunks.
func SparseSuperImages(dir string) ([]string, error) {
	images, err := splitSuperImages(dir)
	if err != nil {
		return nil, err
	}

	if len(images) == 0 {
		return []string{filepath.Join(dir, "super.img")}, nil
	}

	return images, nil
}

// checkSparse reports the first image that is not a sparse image.
func checkSparse(images []string) error {
	for _, image := range images {
		sparse, err := tools.IsSparseImage(image)
		if err != nil {
			return fmt.Errorf("reading %s: %w", image, err)
		}

		if !sparse {
			return fmt.Errorf("split image is not sparse: %s", image)
		}
	}

	return nil
}

func DetectInput(dir string, partitions []string) (InputType, error) {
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

	chunks, err := splitSuperImages(dir)
	if err != nil {
		return "", err
	}
	if len(chunks) > 0 {
		if hasSuper {
			return "", errors.New("both super.img and split super.img.N found, keep only one")
		}

		if err := checkSparse(chunks); err != nil {
			return "", err
		}

		found = append(found, InputSparseSuper)
	}

	images, err := findImages(dir, partitions)
	if err != nil {
		return "", err
	}

	if len(images) > 0 {
		found = append(found, InputImages)
	}

	if len(found) == 0 {
		return "", errors.New("no payload.bin, super.img, super.img.N, or partition images found")
	}

	if len(found) > 1 {
		names := make([]string, len(found))
		for i, inputType := range found {
			names[i] = string(inputType)
		}

		return "", fmt.Errorf("more than one kind of input, keep only one: %s", strings.Join(names, ", "))
	}

	return found[0], nil
}
