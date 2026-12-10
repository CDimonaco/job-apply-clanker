package web

import (
	"io/fs"
	"testing"
)

// Module zips drop every folder named vendor, so `go install ...@version` would build a UI without those files.
func TestNoVendorFolder(t *testing.T) {
	err := fs.WalkDir(FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "vendor" {
			t.Errorf("%s: a folder named vendor is left out of module zips; rename it", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
