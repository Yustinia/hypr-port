package file

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CheckDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", path)
		}

		return fmt.Errorf("checking directory %s: %w", path, err)
	}

	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}

	return nil
}

func CheckDirPrefix(path string, prefix string) error {
	fullPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolving %s: %w", path, err)
	}

	if !strings.HasPrefix(filepath.Base(fullPath), prefix) {
		return fmt.Errorf("folder name must start with %q: %s", prefix, path)
	}

	return nil
}
