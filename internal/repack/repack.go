package repack

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/file"
	"github.com/Yustinia/hypr-port/internal/wrapper"
)

type Config struct {
	Directory      string
	ImageOutputDir string
	Partitions     []string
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

func Repack(binary RepackSet, config Config) (string, error) {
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

		fileContext := filepath.Join(config.ImageOutputDir, "config", partition+"_file_contexts")
		fsConfig := filepath.Join(config.ImageOutputDir, "config", partition+"_fs_config")

		log.Printf("repacking %s", imageDir)
		log.Printf("image size: %d", imageSize)
		log.Printf("%s_file_context: %s", partition, fileContext)
		log.Printf("%s_fs_config: %s", partition, fsConfig)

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

		// add checkRepackOutput
	}

	return outputDir, nil
}
