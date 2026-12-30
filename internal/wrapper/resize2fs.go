package wrapper

import "github.com/Yustinia/hypr-port/internal/execution"

type ConfigResize2fs struct {
	Image string
}

func ResizeMinimum(binary string, config ConfigResize2fs) error {
	return execution.Executor(
		binary,
		"-M", config.Image,
	)
}
