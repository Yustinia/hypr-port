package tools

import (
	"fmt"
	"os"
	"path/filepath"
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
	}, nil
}
