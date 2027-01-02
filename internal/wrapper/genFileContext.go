package wrapper

import "github.com/Yustinia/hypr-port/internal/execution"

type ConfigFileContext struct {
	ImageDir         string
	ImageFormat      string
	ImageContextFile string
}

func GenerateFileContext(binary string, config ConfigFileContext) error {
	return execution.Executor(
		binary,
		"-a",
		"-f", config.ImageFormat,
		"-p", config.ImageDir,
		"-c", config.ImageContextFile,
	)
}
