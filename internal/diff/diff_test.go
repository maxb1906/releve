package diff

import (
	"testing"

	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/snapshot"
)

func find(r *Result, cat, name string) *Change {
	for i := range r.Changes {
		if r.Changes[i].Category == cat && r.Changes[i].Name == name {
			return &r.Changes[i]
		}
	}
	return nil
}

func TestDemoDiff(t *testing.T) {
	a, b := demo.Snapshots()
	r := Compare(a, b, Options{})
	if len(r.Changes) == 0 {
		t.Fatal("aucun écart")
	}
	// Le premier écart doit concerner le focus exe ou un runtime.
	if top := r.Changes[0]; top.Category != "focus" && top.Category != "runtime" {
		t.Fatalf("tri par pertinence : premier = %+v", top)
	}
	vc := find(r, "runtime", "Visual C++ 2015-2022")
	if vc == nil || vc.Type != Modified {
		t.Fatalf("VC++ devrait être modifié : %+v", vc)
	}
	dec := find(r, "env", "Séparateur décimal")
	if dec == nil || dec.Type != Modified || dec.Score < 80 {
		t.Fatalf("séparateur décimal : %+v", dec)
	}
	if c := find(r, "runtime", "ODBC Driver 18 for SQL Server"); c == nil || c.Type != Removed || c.Score < 95 {
		t.Fatalf("pilote ODBC retiré : %+v", c)
	}
	if c := find(r, "env", "TEMP"); c != nil {
		t.Fatal("variable volatile non filtrée")
	}
	if c := find(r, "software", "7-Zip 24.08 (x64)"); c != nil {
		t.Fatal("logiciel identique (date d'installation seule) remonté")
	}
	if r.Stats["software"].Same == 0 {
		t.Fatal("stats")
	}
	// Java 17 → 8 : appariement par nom, pas de faux « modifié ».
	if c := find(r, "runtime", "Java 8 JRE (Oracle)"); c == nil || c.Type != Added {
		t.Fatalf("java 8 : %+v", c)
	}
}

func TestPairVersionInName(t *testing.T) {
	mk := func(name, ver string) *snapshot.Snapshot {
		return &snapshot.Snapshot{Schema: 1, Entities: []snapshot.Entity{{
			Key: snapshot.MakeKey("software", "installed", name, "x", ver), Category: "software", Kind: "win32", Name: name, Version: ver, Publisher: "x"}}}
	}
	r := Compare(mk("7-Zip 23.01 (x64)", "23.01"), mk("7-Zip 24.08 (x64)", "24.08"), Options{})
	if len(r.Changes) != 1 || r.Changes[0].Type != Modified {
		t.Fatalf("%+v", r.Changes)
	}
}

func TestIncludeSame(t *testing.T) {
	a, _ := demo.Snapshots()
	r := Compare(a, a, Options{})
	if len(r.Changes) != 0 {
		t.Fatalf("un relevé comparé à lui-même : %d écarts", len(r.Changes))
	}
	r = Compare(a, a, Options{IncludeSame: true})
	if len(r.Changes) == 0 {
		t.Fatal("IncludeSame")
	}
}
