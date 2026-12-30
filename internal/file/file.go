package file

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func ValidateDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s does not exist: %w", path, err)
		}

		return fmt.Errorf("checking %s: %v", path, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}

	return nil
}

func ValidateDirectoryPrefix(path string, prefix string) error {
	fullPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", path, err)
	}

	if !strings.HasPrefix(filepath.Base(fullPath), prefix) {
		return fmt.Errorf("folder name must start with %q: %s", prefix, path)
	}

	return nil
}
