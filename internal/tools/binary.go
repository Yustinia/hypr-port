package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type binaryConfig struct {
	E2FSCK        string
	ExtractEROFS  string
	FileContext   string
	FSConfig      string
	MakeEXT4      string
	PayloadDumper string
	Simg2Img      string
	Lpunpack      string
	Resize2fs     string
}

func GetBinaries() (binaryConfig, error) {
	wd, err := os.Getwd()
	if err != nil {
		return binaryConfig{}, fmt.Errorf("unable to find binary directory: %w", err)
	}

	binDir := filepath.Join(wd, "bin")

	return binaryConfig{
		E2FSCK:        filepath.Join(binDir, "e2fsck"),
		ExtractEROFS:  filepath.Join(binDir, "extract.erofs"),
		FileContext:   filepath.Join(binDir, "gen_file-contexts"),
		FSConfig:      filepath.Join(binDir, "gen_fs-config"),
		MakeEXT4:      filepath.Join(binDir, "make_ext4fs"),
		PayloadDumper: filepath.Join(binDir, "payload-dumper-go"),
		Simg2Img:      filepath.Join(binDir, "simg2img"),
		Lpunpack:      filepath.Join(binDir, "lpunpack"),
		Resize2fs:     filepath.Join(binDir, "resize2fs"),
	}, nil
}

func (binaries binaryConfig) Check() error {
	paths := []string{
		binaries.E2FSCK,
		binaries.ExtractEROFS,
		binaries.FileContext,
		binaries.FSConfig,
		binaries.MakeEXT4,
		binaries.PayloadDumper,
		binaries.Simg2Img,
		binaries.Lpunpack,
		binaries.Resize2fs,
	}

	var unusable []string

	for _, path := range paths {
		info, err := os.Stat(path)

		if err != nil || info.IsDir() || info.Mode().Perm()&0o111 == 0 {
			unusable = append(unusable, path)
		}

		if len(unusable) > 0 {
			return fmt.Errorf("missing or not executable: %s", strings.Join(unusable, ", "))
		}
	}

	return nil
}
