package unpack

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/preflight"
	"github.com/Yustinia/hypr-port/internal/tools"
)

type Config struct {
	Dir        string
	InputType  preflight.InputType
	Partitions []string
}

type Binaries struct {
	PayloadDumper string
	Simg2Img      string
	Lpunpack      string
}

func unpackPayload(binaries Binaries, config Config, outputDir string) error {
	log.Printf("extracting partitions from payload.bin in %s", config.Dir)

	err := tools.PayloadDumper(binaries.PayloadDumper, tools.PayloadConfig{
		InputFile:  filepath.Join(config.Dir, "payload.bin"),
		Partitions: config.Partitions,
		OutputDir:  outputDir,
	})
	if err != nil {
		return fmt.Errorf("extracting payload.bin: %w", err)
	}

	return nil
}

func unpackSuper(binaries Binaries, config Config, superImage string, outputDir string) error {
	log.Printf("splitting raw super image from %s", config.Dir)

	err := tools.SuperUnpack(binaries.Lpunpack, tools.ConfigSuper{
		Super:     superImage,
		Partition: config.Partitions,
		OutputDir: outputDir,
	})
	if err != nil {
		return fmt.Errorf("splitting %s: %w", superImage, err)
	}

	return nil
}

func unpackSparseSuper(binaries Binaries, config Config, outputDir string) error {
	images, err := preflight.SparseSuperImages(config.Dir)
	if err != nil {
		return err
	}

	rawImage := filepath.Join(outputDir, "super.raw.img")

	log.Printf("converting sparse super.img from %s to raw", config.Dir)

	err = tools.SparseToRaw(binaries.Simg2Img, tools.ConfigSparseRaw{
		SparseImages: images,
		OutputRaw:    rawImage,
	})
	if err != nil {
		return fmt.Errorf("converting super.img: %w", err)
	}

	if err := unpackSuper(binaries, config, rawImage, outputDir); err != nil {
		return err
	}

	// The raw image is large, and outputDir must hold only partition images
	// for extraction to be able to remove it.
	if err := os.Remove(rawImage); err != nil {
		return fmt.Errorf("removing %s: %w", rawImage, err)
	}

	return nil
}

func unpackInto(binaries Binaries, config Config, outputDir string) error {
	superImage := filepath.Join(config.Dir, "super.img")

	switch config.InputType {
	case preflight.InputPayload:
		return unpackPayload(binaries, config, outputDir)
	case preflight.InputSparseSuper:
		return unpackSparseSuper(binaries, config, outputDir)
	case preflight.InputRawSuper:
		return unpackSuper(binaries, config, superImage, outputDir)
	default:
		return fmt.Errorf("unknown input type: %s", config.InputType)
	}
}

func Unpack(binaries Binaries, config Config) (string, error) {
	outputDir := filepath.Join(config.Dir, "unpacked")
	if err := os.RemoveAll(outputDir); err != nil {
		return "", fmt.Errorf("clearing %s: %w", outputDir, err)
	}

	if config.InputType == preflight.InputImages {
		return config.Dir, nil
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", outputDir, err)
	}

	if err := unpackInto(binaries, config, outputDir); err != nil {
		return "", err
	}

	return outputDir, nil
}
