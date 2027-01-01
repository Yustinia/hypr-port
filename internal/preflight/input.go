package preflight

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type InputType string

const (
	InputPayload  InputType = "payload.bin"
	InputSuperRaw InputType = "super.img (raw)"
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

func DetectInputType(dir string) (InputType, error) {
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

	if len(found) == 0 {
		return "", errors.New("no payload.bin or super.img found")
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
