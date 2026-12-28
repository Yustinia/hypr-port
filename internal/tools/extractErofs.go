package tools

type ErofsConfig struct {
	Image     string
	OutputDir string
}

func ExtractErofs(binary string, config ErofsConfig) error {
	return Executor(
		binary,
		"-i", config.Image,
		"-o", config.OutputDir,
		"-x",
	)
}
