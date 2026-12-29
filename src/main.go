package main

import (
	"errors"
	"flag"
	"fmt"
	"log"

	"github.com/Yustinia/hypr-port/internal/extract"
	"github.com/Yustinia/hypr-port/internal/file"
	"github.com/Yustinia/hypr-port/internal/preflight"
	"github.com/Yustinia/hypr-port/internal/tools"
	"github.com/Yustinia/hypr-port/internal/unpack"
)

type options struct {
	HostDir string
	PortDir string
	Output  string
}

func parseOptions() (options, error) {
	var opts options

	flag.StringVar(&opts.HostDir, "host", "", "folder of the host ROM, named host_*")
	flag.StringVar(&opts.PortDir, "port", "", "folder of the port ROM, named port_*")
	flag.StringVar(&opts.Output, "o", "out/super.img", "output super image")
	flag.Parse()

	if flag.NArg() > 0 {
		return options{}, fmt.Errorf("unexpected argument: %s", flag.Arg(0))
	}

	if opts.HostDir == "" || opts.PortDir == "" {
		return options{}, errors.New("both --host and --port are required")
	}

	return opts, nil
}

func checkFolder(path string, prefix string) error {
	if err := file.CheckDirectory(path); err != nil {
		return err
	}

	return file.CheckDirPrefix(path, prefix)
}

func checkInput(dir string, partitions []string) (preflight.InputType, error) {
	inputType, err := preflight.DetectInput(dir, partitions)
	if err != nil {
		return "", err
	}

	// Other input types can only be checked after unpacking.
	if inputType == preflight.InputImages {
		if err := preflight.CheckImages(dir, partitions); err != nil {
			return "", err
		}
	}

	return inputType, nil
}

func run() error {
	opts, err := parseOptions()
	if err != nil {
		return err
	}

	if err := checkFolder(opts.HostDir, "host_"); err != nil {
		return fmt.Errorf("host: %w", err)
	}

	if err := checkFolder(opts.PortDir, "port_"); err != nil {
		return fmt.Errorf("port: %w", err)
	}

	hostInput, err := checkInput(opts.HostDir, preflight.HostParts)
	if err != nil {
		return fmt.Errorf("host: %w", err)
	}

	portInput, err := checkInput(opts.PortDir, preflight.PortParts)
	if err != nil {
		return fmt.Errorf("port: %w", err)
	}

	binaries, err := tools.GetBinaries()
	if err != nil {
		return err
	}

	if err := binaries.Check(); err != nil {
		return err
	}

	log.Printf("host:   %s (%s)\n", opts.HostDir, hostInput)
	log.Printf("port:   %s (%s)\n", opts.PortDir, portInput)
	log.Printf("output: %s\n", opts.Output)
	log.Println("preflight checks passed")

	unpackBinaries := unpack.Binaries{
		PayloadDumper: binaries.PayloadDumper,
		Simg2Img:      binaries.Simg2Img,
		Lpunpack:      binaries.Lpunpack,
	}

	// Each ROM is unpacked and then extracted before moving to the next,
	// so that fewer images are on disk at the same time.
	roms := []struct {
		name       string
		dir        string
		inputType  preflight.InputType
		partitions []string
	}{
		{"host", opts.HostDir, hostInput, preflight.HostParts},
		{"port", opts.PortDir, portInput, preflight.PortParts},
	}

	for _, rom := range roms {
		imageDir, err := unpack.Unpack(unpackBinaries, unpack.Config{
			Dir:        rom.dir,
			InputType:  rom.inputType,
			Partitions: rom.partitions,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}

		err = extract.Extract(binaries.ExtractEROFS, extract.Config{
			Dir:        rom.dir,
			ImageDir:   imageDir,
			Partitions: rom.partitions,
			// Loose images belong to the user and are never removed.
			RemoveImages: rom.inputType != preflight.InputImages,
		})
		if err != nil {
			return fmt.Errorf("%s: %w", rom.name, err)
		}
	}

	return nil
}

func main() {
	log.SetFlags(log.Ltime)

	if err := run(); err != nil {
		log.Fatalln("error:", err)
	}
}
