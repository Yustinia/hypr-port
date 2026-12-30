package wrapper

import (
	"strings"

	"github.com/Yustinia/hypr-port/internal/execution"
)

type ConfigPayload struct {
	PayloadFile string
	Partitions  []string
	OutputDir   string
}

func PayloadDumper(binary string, config ConfigPayload) error {
	partitions := strings.Join(config.Partitions, ",")

	return execution.Executor(
		binary,
		"-p", partitions,
		"-o", config.OutputDir,
		config.PayloadFile,
	)
}
