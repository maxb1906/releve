package snapshot

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func sample() *Snapshot {
	return &Snapshot{
		Schema: SchemaVersion, Tool: "releve", ToolVersion: "test",
		CreatedAt: time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC),
		Host:      Host{Hostname: "POSTE-A", Arch: "amd64"},
		Entities: []Entity{
			{Key: "software:win32:B", Category: CatSoftware, Kind: "win32", Name: "B", Version: "2"},
			{Key: "software:win32:a", Category: CatSoftware, Kind: "win32", Name: "A", Version: "1"},
			{Key: "software:win32:a", Category: CatSoftware, Kind: "win32", Name: "A", Version: "1.1"},
		},
	}
}

func TestRoundTripZstd(t *testing.T) {
	s := sample()
	p := filepath.Join(t.TempDir(), "a.releve")
	if err := WriteFile(p, s, ""); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFile(p, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entities) != 3 || got.Entities[0].Key != "software:win32:a" || got.Entities[1].Key != "software:win32:a#2" {
		t.Fatalf("normalisation inattendue : %+v", got.Entities)
	}
}

func TestEncrypted(t *testing.T) {
	s := sample()
	s.ContainsKeys = true
	if _, err := Encode(s, ""); !errors.Is(err, ErrKeysNeedEncryption) {
		t.Fatalf("attendu ErrKeysNeedEncryption, obtenu %v", err)
	}
	data, err := Encode(s, "secret")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decode(data, ""); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("attendu ErrPasswordRequired, obtenu %v", err)
	}
	if _, err := Decode(data, "faux"); err == nil {
		t.Fatal("mauvaise phrase de passe acceptée")
	}
	got, err := Decode(data, "secret")
	if err != nil || got.Host.Hostname != "POSTE-A" {
		t.Fatalf("déchiffrement : %v", err)
	}
}

func TestPlainJSONAndSchema(t *testing.T) {
	if _, err := Decode([]byte(`{"schema":99,"tool":"releve"}`), ""); err == nil {
		t.Fatal("schéma futur accepté")
	}
	if _, err := Decode([]byte(`{"schema":1,"tool":"releve","host":{"hostname":"X"}}`), ""); err != nil {
		t.Fatal(err)
	}
}

func TestGroup(t *testing.T) {
	a := Entity{Category: "runtime", Kind: "dotnet", Name: "Microsoft.NETCore.App", Arch: "x64", Version: "8.0.10"}
	b := a
	b.Version = "8.0.11"
	if a.Group() != b.Group() {
		t.Fatal("le groupe ne doit pas dépendre de la version")
	}
}
