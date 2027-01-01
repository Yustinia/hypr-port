package repack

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
	ImageOutputDir string
	Partitions     []string
	Format         string
}

type RepackSet struct {
	MakeExt4       string
	GenFileContext string
	GenFSConfig    string
	Resize2fs      string
}

func calculateImageSize(directorySize uint64) uint64 {
	const (
		headroomPercent = 15
		minimumHeadroom = 16 * 1024 * 1024 // 16MiB
	)

	headroom := directorySize * headroomPercent / 100

	if headroom < minimumHeadroom {
		headroom = minimumHeadroom
	}

	return directorySize + headroom
}

func regenerateContext(binary RepackSet, config Config, partition string) error {
	configDir := filepath.Join(config.ImageOutputDir, "config")

	err := wrapper.GenerateFSConfig(binary.GenFSConfig, wrapper.ConfigFSConfig{
		ImageDir:        filepath.Join(config.ImageOutputDir, partition),
		ImageConfigFile: filepath.Join(configDir, model.FSConfigFile(partition)),
	})
	if err != nil {
		return fmt.Errorf("generate fs config: %w", err)
	}
	log.Printf("regenerated %s", model.FSConfigFile(partition))

	err = wrapper.GenerateFileContext(binary.GenFileContext, wrapper.ConfigFileContext{
		ImageDir:         filepath.Join(config.ImageOutputDir, partition),
		ImageFormat:      config.Format,
		ImageContextFile: filepath.Join(configDir, model.FileContextFile(partition)),
	})
	if err != nil {
		return fmt.Errorf("generate file context: %w", err)
	}
	log.Printf("regenerated %s", model.FileContextFile(partition))

	return nil
}

func Repack(binary RepackSet, config Config) (string, error) {
	configDir := filepath.Join(config.ImageOutputDir, "config")
	outputDir := filepath.Join(config.Directory, "repack")
	if err := os.RemoveAll(outputDir); err != nil {
		return "", err
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", outputDir, err)
	}

	for _, partition := range config.Partitions {
		imageDir := filepath.Join(config.ImageOutputDir, partition)
		imageSize, err := file.DirectorySize(imageDir)
		if err != nil {
			return "", fmt.Errorf("unable to get size: %w", err)
		}
		imageSize = calculateImageSize(imageSize)

		fsConfig := filepath.Join(configDir, model.FSConfigFile(partition))
		fileContext := filepath.Join(configDir, model.FileContextFile(partition))

		log.Printf("repacking %s", imageDir)
		log.Printf("image size: %d", imageSize)

		if err := regenerateContext(binary, config, partition); err != nil {
			return "", fmt.Errorf("failed to generate for %s: %w", partition, err)
		}
		log.Printf("successfully generated context for %s", partition)

		err = wrapper.MakeExt4(
			binary.MakeExt4,
			wrapper.ConfigExt4{
				ImageFileContext: fileContext,
				ImageFSConfig:    fsConfig,
				ImageSize:        imageSize,
				ImageLabel:       "/" + partition,
				ImageMountpoint:  "/" + partition,
				ImageDir:         imageDir,
				OutputName:       filepath.Join(outputDir, partition+".img"),
			},
		)
		if err != nil {
			return "", fmt.Errorf("repacking %s: %w", imageDir, err)
		}
		log.Printf("repacked %s to %s", partition, model.PartitionFormat.EXT4)

		// add checkRepackOutput
	}

	return outputDir, nil
}
