package tools

import "strconv"

type ConfigExt4 struct {
	FileContext  string
	FSConfig     string
	Size         int
	Label        string
	MountPoint   string
	OutputImage  string
	ExtractedDir string
}

func ExtractExt4(binary string, config ConfigExt4) error {
	return Executor(
		binary,
		"-J", "-T", "-1",
		"-S", config.FileContext,
		"-C", config.FSConfig,
		"-l", strconv.Itoa(config.Size),
		"-L", config.Label,
		"-a", config.MountPoint,
		config.OutputImage,
		config.ExtractedDir,
	)
}
