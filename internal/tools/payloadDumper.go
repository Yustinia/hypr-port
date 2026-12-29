package tools

import "strings"

type PayloadConfig struct {
	Name       string
	InputFile  string
	Partitions []string
	OutputDir  string
}

func PayloadDumper(binary string, config PayloadConfig) error {
	partitions := strings.Join(config.Partitions, ",")

	return Executor(
		binary,
		"-p", partitions,
		"-o", config.OutputDir,
		config.InputFile,
	)
}
