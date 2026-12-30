package execution

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Executor(binary string, args ...string) error {
	cmd := exec.Command(binary, args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", filepath.Base(binary), err)
	}

	return nil
}
