package unpack

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/Yustinia/hypr-port/internal/preflight"
	"github.com/Yustinia/hypr-port/internal/wrapper"
)

type Config struct {
	Directory  string
	InputType  preflight.InputType
	Partitions []string
}

type UnpackSet struct {
	PayloadDumper string
	Simg2Img      string
	Lpunpack      string
}

func unpackPayload(binary UnpackSet, config Config, outputDir string) error {
	log.Printf("extracting partitions from payload.bin in %s", config.Directory)
	log.Printf("partitions: %s", strings.Join(config.Partitions, ", "))

	err := wrapper.PayloadDumper(binary.PayloadDumper, wrapper.ConfigPayload{
		PayloadFile: filepath.Join(config.Directory, "payload.bin"),
		Partitions:  config.Partitions,
		OutputDir:   outputDir,
	})
	if err != nil {
		return fmt.Errorf("extracting payload.bin: %w", err)
	}

	return nil
}

func unpackSuperRaw(binary UnpackSet, config Config, outputDir string) error {
	log.Printf("extracting partitions from super.img in %s", config.Directory)
	log.Printf("partitions: %s", strings.Join(config.Partitions, ", "))

	err := wrapper.SuperUnpack(binary.Lpunpack, wrapper.ConfigSuper{
		SuperInput: filepath.Join(config.Directory, "super.img"),
		Partitions: config.Partitions,
		OutputDir:  outputDir,
	})
	if err != nil {
		return fmt.Errorf("extracting super.img: %w", err)
	}

	return nil
}

func unpackInto(binary UnpackSet, config Config, outputDir string) error {
	switch config.InputType {
	case preflight.InputPayload:
		return unpackPayload(binary, config, outputDir)
	case preflight.InputSuperRaw:
		return unpackSuperRaw(binary, config, outputDir)
	default:
		return fmt.Errorf("uncalled input type: %s", config.InputType)
	}
}

func Unpack(binary UnpackSet, config Config) (string, error) {
	outputDir := filepath.Join(config.Directory, "unpack")
	if err := os.RemoveAll(outputDir); err != nil {
		return "", fmt.Errorf("clearing %s: %w", outputDir, err)
	}

	// if config.InputType == preflight.InputPartitions {
	// 	return config.Directory, nil
	// }

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating %s: %w", outputDir, err)
	}

	if err := unpackInto(binary, config, outputDir); err != nil {
		return "", err
	}

	return outputDir, nil
}
