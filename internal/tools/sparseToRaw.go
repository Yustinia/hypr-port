package tools

import (
	"fmt"
	"os"
)

type ConfigSparseRaw struct {
	SparseImages []string
	OutputRaw    string
}

func SparseToRaw(binary string, config ConfigSparseRaw) error {
	for _, image := range config.SparseImages {
		sparse, err := isSparseImage(image)

		if err != nil {
			return fmt.Errorf("checking image %s: %w", image, err)
		}

		if !sparse {
			return fmt.Errorf("%s not a sparse image", image)
		}
	}

	fullArgs := append(config.SparseImages, config.OutputRaw)

	return Executor(
		binary,
		fullArgs...,
	)
}

func IsSparseImage(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	magic := make([]byte, 4)

	if _, err := file.Read(magic); err != nil {
		return false, err
	}

	return magic[0] == 0x3a &&
		magic[1] == 0xff &&
		magic[2] == 0x26 &&
		magic[3] == 0xed, nil
}
