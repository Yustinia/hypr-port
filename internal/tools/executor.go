package tools

import (
	"os"
	"os/exec"
)

func Executor(binary string, args ...string) error {
	cmd := exec.Command(binary, args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
