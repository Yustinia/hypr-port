package tools

type ConfigE2fsck struct {
	Image string
}

func VerifyE2fsck(binary string, config ConfigE2fsck) error {
	return Executor(
		binary,
		"-f", "-y",
		config.Image,
	)
}
