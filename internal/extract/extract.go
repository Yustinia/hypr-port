package extract

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/file"
	"github.com/Yustinia/hypr-port/internal/tools"
)

type Config struct {
	Dir          string
	ImageDir     string
	Partitions   []string
	RemoveImages bool
}

func checkOutput(outputDir string, partition string) error {
	if err := file.CheckDirectory(filepath.Join(outputDir, partition)); err != nil {
		return err
	}

	for _, suffix := range []string{
		"_fs_config",
		"_file_contexts",
		"_fs_options",
	} {
		path := filepath.Join(outputDir, "config", partition+suffix)

		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("missing config file: %w", err)
		}
	}

	return nil
}

func Extract(binary string, config Config) error {
	outputDir := filepath.Join(config.Dir, "extracted")

	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("clearing %s: %w", outputDir, err)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", outputDir, err)
	}

	for _, partition := range config.Partitions {
		image := filepath.Join(config.ImageDir, partition+".img")

		log.Printf("extracting %s", image)

		err := tools.ExtractErofs(binary, tools.ErofsConfig{
			Image:     image,
			OutputDir: outputDir,
		})
		if err != nil {
			return fmt.Errorf("extracting %s: %w", image, err)
		}

		if err := checkOutput(outputDir, partition); err != nil {
			return fmt.Errorf("extracting %s: %w", image, err)
		}

		if config.RemoveImages {
			if err := os.Remove(image); err != nil {
				return fmt.Errorf("removing %s: %w", image, err)
			}
		}
	}

	if config.RemoveImages {
		if err := os.Remove(config.ImageDir); err != nil {
			return fmt.Errorf("removing %s: %w", config.ImageDir, err)
		}
	}

	return nil
}
