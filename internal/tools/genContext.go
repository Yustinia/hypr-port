package tools

import (
	"fmt"

	"github.com/Yustinia/hypr-port/internal/file"
)

type ConfigFS struct {
	ExtractDir string
	ConfigFile string
}

type ConfigFileContext struct {
	Format     string
	ExtractDir string
	ConfigFile string
}

func GenerateFSConfig(binary string, config ConfigFS) error {
	if err := file.CheckDirectory(config.ExtractDir); err != nil {
		return fmt.Errorf("directory at %s: %w", config.ExtractDir, err)
	}

	return Executor(
		binary,
		"-p", config.ExtractDir,
		"-c", config.ConfigFile,
	)
}

func GenerateFileContext(binary string, config ConfigFileContext) error {
	if err := file.CheckDirectory(config.ExtractDir); err != nil {
		return fmt.Errorf("directory at %s: %w", config.ExtractDir, err)
	}

	return Executor(
		binary,
		"-a",
		"-f", config.Format,
		"-p", config.ExtractDir,
		"-c", config.ConfigFile,
	)
}
