package tools

import "github.com/Yustinia/hypr-port/internal/file"

type ConfigFS struct {
	ExtractDir string
	ConfigDir  string
}

type ConfigFileContext struct {
	Format     string
	ExtractDir string
	ConfigDir  string
}

func checkExtractConfigDir(configDir string, extractDir string) error {
	if err := file.CheckDirectory(configDir); err != nil {
		return err
	}

	if err := file.CheckDirectory(extractDir); err != nil {
		return err
	}

	return nil
}

func GenerateFSConfig(binary string, config ConfigFS) error {
	if err := checkExtractConfigDir(config.ConfigDir, config.ExtractDir); err != nil {
		return err
	}

	return Executor(
		binary,
		"-p", config.ExtractDir,
		"-c", config.ConfigDir,
	)
}

func GenerateFileContext(binary string, config ConfigFileContext) error {
	if err := checkExtractConfigDir(config.ConfigDir, config.ExtractDir); err != nil {
		return err
	}

	return Executor(
		binary,
		"-a",
		"-f", config.Format,
		"-p", config.ExtractDir,
		"-c", config.ConfigDir,
	)
}
