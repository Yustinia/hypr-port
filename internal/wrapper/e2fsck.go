package wrapper

import (
	"errors"
	"log"
	"os/exec"

	"github.com/Yustinia/hypr-port/internal/execution"
)

// e2fsckCorrected is the exit status e2fsck returns after fixing errors.
const e2fsckCorrected = 1

type ConfigE2fsck struct {
	Image string
}

// RepairE2fsck checks the image and fixes any errors in place.
func RepairE2fsck(binary string, config ConfigE2fsck) error {
	err := execution.Executor(
		binary,
		"-f", "-y",
		config.Image,
	)

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == e2fsckCorrected {
		log.Printf("e2fsck corrected errors in %s", config.Image)
		return nil
	}

	return err
}

// VerifyE2fsck checks the image without modifying it.
func VerifyE2fsck(binary string, config ConfigE2fsck) error {
	return execution.Executor(
		binary,
		"-f", "-n",
		config.Image,
	)
}
