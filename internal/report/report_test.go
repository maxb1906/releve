package report

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/diff"
	"github.com/maxb1906/releve/internal/fleet"
)

var now = time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)

func TestHTML(t *testing.T) {
	a, b := demo.Snapshots()
	var buf bytes.Buffer
	if err := InventoryHTML(&buf, b, Options{Now: now}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "PHARMA-CAISSE2") || !strings.Contains(buf.String(), "Fin de vie") || strings.Contains(buf.String(), "http") && strings.Contains(buf.String(), "<script src") {
		t.Fatal("inventaire HTML incomplet ou non autonome")
	}
	buf.Reset()
	if err := DiffHTML(&buf, diff.Compare(a, b, diff.Options{}), Options{Now: now}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Séparateur décimal") {
		t.Fatal("diff HTML")
	}
	buf.Reset()
	if err := FleetHTML(&buf, fleet.Build(demo.Fleet(), nil, 90, now), Options{Now: now}); err != nil {
		t.Fatal(err)
	}
}

func TestMaskAndCSV(t *testing.T) {
	_, b := demo.Snapshots()
	for i, e := range b.Entities {
		if e.Category == "license" {
			b.Entities[i].Attrs["key"] = "W269N-WFGWX-YVC9B-4J6C9-T83GX"
			b.Entities[i].Attrs["key_full"] = "true"
		}
	}
	var buf bytes.Buffer
	if err := CSV(&buf, FlatTable(b, Options{})); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "W269N") || !strings.Contains(buf.String(), "XXXXX-XXXXX-XXXXX-XXXXX-T83GX") {
		t.Fatal("clé non masquée dans le CSV")
	}
	if sanitizeRow([]string{"=cmd()"})[0] != "'=cmd()" || sanitizeRow([]string{"-12.5"})[0] != "-12.5" {
		t.Fatal("injection de formule")
	}
}

func TestXLSX(t *testing.T) {
	a, b := demo.Snapshots()
	var buf bytes.Buffer
	tables := append(InventoryTables(a, Options{Now: now}), DiffTable(diff.Compare(a, b, diff.Options{})))
	if err := XLSX(&buf, tables); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(z.File) != 5+len(tables) {
		t.Fatalf("%d fichiers dans le zip", len(z.File))
	}
	if colName(0) != "A" || colName(25) != "Z" || colName(26) != "AA" {
		t.Fatal("colonnes")
	}
}
