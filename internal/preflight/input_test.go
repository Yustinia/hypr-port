package preflight

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

var (
	sparseData = []byte{0x3a, 0xff, 0x26, 0xed}
	rawData    = []byte{0, 0, 0, 0}
)

func writeFiles(t *testing.T, files map[string][]byte) string {
	t.Helper()

	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	return dir
}

func TestSparseSuperImagesOrder(t *testing.T) {
	files := map[string][]byte{"super.img.bak": rawData}
	for i := range 12 {
		files["super.img."+strconv.Itoa(i)] = sparseData
	}
	dir := writeFiles(t, files)

	var want []string
	for i := range 12 {
		want = append(want, filepath.Join(dir, "super.img."+strconv.Itoa(i)))
	}

	got, err := SparseSuperImages(dir)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDetectInputSuper(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string][]byte
		want    InputType
		wantErr bool
	}{
		{"single sparse", map[string][]byte{"super.img": sparseData}, InputSparseSuper, false},
		{"single raw", map[string][]byte{"super.img": rawData}, InputRawSuper, false},
		{"split", map[string][]byte{"super.img.0": sparseData, "super.img.1": sparseData}, InputSparseSuper, false},
		{"missing first chunk", map[string][]byte{"super.img.1": sparseData}, "", true},
		{"gap", map[string][]byte{"super.img.0": sparseData, "super.img.2": sparseData}, "", true},
		{"raw chunk", map[string][]byte{"super.img.0": sparseData, "super.img.1": rawData}, "", true},
		{"single and split", map[string][]byte{"super.img": sparseData, "super.img.0": sparseData}, "", true},
		{"split and payload", map[string][]byte{"super.img.0": sparseData, "payload.bin": rawData}, "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := DetectInput(writeFiles(t, test.files), PortParts)

			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, test.wantErr)
			}

			if got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
