package tools

type ConfigResize2fs struct {
	Image string
}

func ResizeMinimum(binary string, config ConfigResize2fs) error {
	return Executor(
		binary,
		"-M", config.Image,
	)
}
