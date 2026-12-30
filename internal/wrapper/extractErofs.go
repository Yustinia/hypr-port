package wrapper

import "github.com/Yustinia/hypr-port/internal/execution"

type ConfigErofs struct {
	Image     string
	OutputDir string
}

func ExtractErofs(binary string, config ConfigErofs) error {
	return execution.Executor(
		binary,
		"-i", config.Image,
		"-o", config.OutputDir,
		"-x",
	)
}
