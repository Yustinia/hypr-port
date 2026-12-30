package wrapper

import "github.com/Yustinia/hypr-port/internal/execution"

type ConfigFSConfig struct {
	ImageDir        string
	ImageConfigFile string
}

func GenerateFSConfig(binary string, config ConfigFSConfig) error {
	return execution.Executor(
		binary,
		"-p", config.ImageDir,
		"-c", config.ImageConfigFile,
	)
}
