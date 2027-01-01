package extract

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/file"
	"github.com/Yustinia/hypr-port/internal/model"
	"github.com/Yustinia/hypr-port/internal/wrapper"
)

type Config struct {
	Directory      string
	ImageDirectory string
	Partitions     []string
}

func checkExtractionOutput(outputDir string, partition string) error {
	configKeys := model.ConfigKeys

	if err := file.ValidateDirectory(filepath.Join(outputDir, partition)); err != nil {
		return err
	}

	for _, suffix := range []string{
		configKeys.FS,
		configKeys.File,
		configKeys.Options,
	} {
		path := filepath.Join(outputDir, "config", partition+suffix)

		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("missing config file: %w", err)
		}
	}

	return nil
}

func Extract(binary string, config Config) (string, error) {
	outputDir := filepath.Join(config.Directory, "extract")
	if err := os.RemoveAll(outputDir); err != nil {
		return "", fmt.Errorf("cleaning %s: %w", outputDir, err)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", outputDir, err)
	}

	for _, partition := range config.Partitions {
		image := filepath.Join(config.ImageDirectory, partition+".img")

		log.Printf("extracting %s", image)

		err := wrapper.ExtractErofs(binary, wrapper.ConfigErofs{
			Image:     image,
			OutputDir: outputDir,
		})
		if err != nil {
			return "", fmt.Errorf("extracting %s: %w", image, err)
		}

		if err := checkExtractionOutput(outputDir, partition); err != nil {
			return "", fmt.Errorf("extracting %s: %w", image, err)
		}
	}

	return outputDir, nil
}
