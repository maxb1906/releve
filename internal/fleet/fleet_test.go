package fleet

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/snapshot"
)

func TestBuild(t *testing.T) {
	snaps := demo.Fleet()
	dir := t.TempDir()
	for _, s := range snaps {
		if err := snapshot.WriteFile(filepath.Join(dir, s.Name()+".releve"), s, ""); err != nil {
			t.Fatal(err)
		}
	}
	loaded, _, warns := LoadDir(dir, "")
	if len(loaded) != 5 || len(warns) != 0 {
		t.Fatalf("%d relevés, %v", len(loaded), warns)
	}
	f := Build(loaded, nil, 90, time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC))
	var zip *Row
	for i := range f.Rows {
		if f.Rows[i].Kind == "win32" && f.Rows[i].Publisher == "Igor Pavlov" {
			zip = &f.Rows[i]
		}
	}
	if zip == nil || !zip.Divergent || zip.Present != 5 || zip.Latest != "24.08" {
		t.Fatalf("7-Zip : %+v", zip)
	}
	if len(f.Certs) == 0 {
		t.Fatal("certificats expirants")
	}
}
