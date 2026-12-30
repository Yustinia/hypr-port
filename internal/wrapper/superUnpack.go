package wrapper

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/execution"
)

type ConfigSuper struct {
	SuperInput string
	Partition  []string
	OutputDir  string
}

func SuperUnpack(binary string, config ConfigSuper) error {
	for _, partition := range config.Partition {
		partitionSuffix := partition + "_a"

		if err := execution.Executor(
			binary,
			"-p", partitionSuffix,
			config.SuperInput,
			config.OutputDir,
		); err != nil {
			return err
		}

		oldName := filepath.Join(config.OutputDir, partitionSuffix+".img")
		newName := filepath.Join(config.OutputDir, partition+".img")

		if err := os.Rename(oldName, newName); err != nil {
			return fmt.Errorf("renaming %s: %w", oldName, err)
		}
	}

	return nil
}
