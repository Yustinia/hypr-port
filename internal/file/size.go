package file

import (
	"io/fs"
	"path/filepath"
)

func DirectorySize(path string) (uint64, error) {
	var totalSize uint64

	err := filepath.WalkDir(path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}

			totalSize += uint64(info.Size())
		}

		return nil
	})

	return uint64(totalSize), err
}
