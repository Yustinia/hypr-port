package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/Yustinia/hypr-port/internal/execution"
	"github.com/Yustinia/hypr-port/internal/extract"
	"github.com/Yustinia/hypr-port/internal/file"
	"github.com/Yustinia/hypr-port/internal/fsck"
	"github.com/Yustinia/hypr-port/internal/model"
	"github.com/Yustinia/hypr-port/internal/preflight"
	"github.com/Yustinia/hypr-port/internal/repack"
	"github.com/Yustinia/hypr-port/internal/resize"
	"github.com/Yustinia/hypr-port/internal/unpack"
)

func checkDirectory(path string, prefix string) error {
	if err := file.ValidateDirectory(path); err != nil {
		return err
	}

	return file.ValidateDirectoryPrefix(path, prefix)

}

func checkInput(dir string, partitions []string) (preflight.InputType, error) {
	inputType, err := preflight.DetectInputType(dir, partitions)
	if err != nil {
		return "", err
	}

	if inputType == preflight.InputPartitions {
		if err := preflight.CheckMissingImages(dir, partitions); err != nil {
			return "", err
		}
	}

	return inputType, nil
}

func run() error {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("cannot find working directory: %w", err)
	}

	// establish directories
	workHost := filepath.Join(wd, "work", "host_munch")
	workPort := filepath.Join(wd, "work", "port_munch")
	outputDir := filepath.Join(wd, "out")

	// set options
	opts := model.Options{
		HostDirectory:   workHost,
		PortDirectory:   workPort,
		OutputDirectory: outputDir,
	}

	// validate directories and prefix of host and port
	if err := checkDirectory(opts.HostDirectory, "host_"); err != nil {
		return fmt.Errorf("host: %w", err)
	}

	if err := checkDirectory(opts.PortDirectory, "port_"); err != nil {
		return fmt.Errorf("port: %w", err)
	}

	// obtain input type of host and port
	hostInputType, err := checkInput(opts.HostDirectory, model.HostPartitions)
	if err != nil {
		return fmt.Errorf("host: %w", err)
	}

	portInputType, err := checkInput(opts.PortDirectory, model.PortPartitions)
	if err != nil {
		return fmt.Errorf("port: %w", err)
	}

	// obtain executables
	binaries, err := execution.GetExecutables()
	if err != nil {
		return err
	}
	if err := binaries.Check(); err != nil {
		return err
	}

	// print host and port directory and input type
	log.Printf("host:		%s (%s)\n", opts.HostDirectory, hostInputType)
	log.Printf("port:		%s (%s)\n", opts.PortDirectory, portInputType)
	log.Printf("output:		%s\n", opts.OutputDirectory)

	// obtain executables for unpacking
	unpackBinaries := unpack.UnpackSet{
		PayloadDumper: binaries.PayloadDumper,
		Simg2Img:      binaries.Simg2Img,
		Lpunpack:      binaries.Lpunpack,
	}

	repackBinaries := repack.RepackSet{
		MakeExt4:       binaries.MakeExt4,
		GenFileContext: binaries.GenFileContext,
		GenFSConfig:    binaries.GenFSConfig,
		Resize2fs:      binaries.Resize2fs,
	}

	// define rom components
	roms := []struct {
		name       string
		directory  string
		inputType  preflight.InputType
		partitions []string
	}{
		{
			name:       "host",
			directory:  opts.HostDirectory,
			inputType:  hostInputType,
			partitions: model.HostPartitions,
		},
		{
			name:       "port",
			directory:  opts.PortDirectory,
			inputType:  portInputType,
			partitions: model.PortPartitions,
		},
	}

	// loop through host and port roms
	for _, rom := range roms {
		// unpack partition images from payload or super (raw)
		imageDirectory, err := unpack.Unpack(unpackBinaries, unpack.Config{
			Directory:  rom.directory,
			InputType:  rom.inputType,
			Partitions: rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("partition directory of %s: %s", rom.name, imageDirectory)

		// extract the partitions and return the extract directory
		extractDir, err := extract.Extract(binaries.ExtractErofs, extract.Config{
			Directory:      rom.directory,
			ImageDirectory: imageDirectory,
			Partitions:     rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("extracted partitions of %s: %s", rom.name, extractDir)

		// repack the extracted partitions and return the repack directory
		repackDir, err := repack.Repack(repackBinaries, repack.Config{
			Directory:      rom.directory,
			ImageOutputDir: extractDir,
			Partitions:     rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("repacked partitions of %s: %s", rom.name, repackDir)

		// repair and verify the repacked images
		err = fsck.Fsck(binaries.E2fsck, fsck.Config{
			ImageDirectory: repackDir,
			Partitions:     rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("checked partitions of %s: %s", rom.name, repackDir)

		// resize the partition image to minimum for conserve space
		err = resize.Resize(binaries.Resize2fs, resize.Config{
			ImageDirectory: repackDir,
			Partitions:     rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("resized %s partitions to minimum: %s", rom.name, repackDir)

		// repair and verify the resized image
		err = fsck.Fsck(binaries.E2fsck, fsck.Config{
			ImageDirectory: repackDir,
			Partitions:     rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		log.Printf("checked resized partitions of %s: %s", rom.name, repackDir)
	}

	return nil
}

func main() {
	log.SetFlags(log.Ltime)

	if err := run(); err != nil {
		log.Fatalf("error: %v\n", err)
	}
}
