package wrapper

import "github.com/Yustinia/hypr-port/internal/execution"

type ConfigE2fsck struct {
	Image string
}

func VerifyE2fsck(binary string, config ConfigE2fsck) error {
	return execution.Executor(
		binary,
		"-f", "-y",
		config.Image,
	)
}
