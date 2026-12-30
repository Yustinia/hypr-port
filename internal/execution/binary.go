package execution

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type configExecutables struct {
	E2fsck         string
	ExtractErofs   string
	GenFileContext string
	GenFSConfig    string
	MakeExt4       string
	PayloadDumper  string
	Simg2Img       string
	Lpunpack       string
	Resize2fs      string
}

func GetExecutables() (configExecutables, error) {
	wd, err := os.Getwd()
	if err != nil {
		return configExecutables{}, fmt.Errorf("unable to find working directory: %w", err)
	}

	binDir := filepath.Join(wd, "bin")

	return configExecutables{
		E2fsck:         filepath.Join(binDir, "e2fsck"),
		ExtractErofs:   filepath.Join(binDir, "extract.erofs"),
		GenFileContext: filepath.Join(binDir, "gen_file-contexts"),
		GenFSConfig:    filepath.Join(binDir, "gen_fs-config"),
		MakeExt4:       filepath.Join(binDir, "make_ext4fs"),
		PayloadDumper:  filepath.Join(binDir, "payload-dumper-go"),
		Simg2Img:       filepath.Join(binDir, "simg2img"),
		Lpunpack:       filepath.Join(binDir, "lpunpack"),
		Resize2fs:      filepath.Join(binDir, "resize2fs"),
	}, nil
}

func (binaries configExecutables) Check() error {
	paths := []string{
		binaries.E2fsck,
		binaries.ExtractErofs,
		binaries.GenFileContext,
		binaries.GenFSConfig,
		binaries.MakeExt4,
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
			continue
		}

		if len(unusable) > 0 {
			return fmt.Errorf("missing or not executable: %s", strings.Join(unusable, ", "))
		}
	}

	return nil
}
