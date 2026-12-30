package wrapper

import (
	"strconv"

	"github.com/Yustinia/hypr-port/internal/execution"
)

type ConfigExt4 struct {
	ImageFileContext string
	ImageFSConfig    string
	ImageSize        int
	ImageLabel       string
	ImageMountpoint  string
	ImageDir         string
	OutputName       string
}

func ExtractExt4(binary string, config ConfigExt4) error {
	return execution.Executor(
		binary,
		"-J", "-T", "-1",
		"-S", config.ImageFileContext,
		"-C", config.ImageFSConfig,
		"-l", strconv.Itoa(config.ImageSize),
		"-L", config.ImageLabel,
		"-a", config.ImageMountpoint,
		config.OutputName,
		config.ImageDir,
	)
}
