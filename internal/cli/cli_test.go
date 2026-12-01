package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(t *testing.T, args ...string) (int, string) {
	t.Helper()
	var out, errb bytes.Buffer
	Stdout, Stderr = &out, &errb
	code := Run(args)
	return code, out.String() + errb.String()
}

func TestEndToEnd(t *testing.T) {
	dir := t.TempDir()
	if code, out := run(t, "demo", "-o", dir); code != 0 {
		t.Fatal(out)
	}
	a, b := filepath.Join(dir, "PHARMA-REF.releve"), filepath.Join(dir, "PHARMA-CAISSE2.releve")
	html := filepath.Join(dir, "d.html")
	code, out := run(t, "diff", a, b, "--html", html, "--xlsx", filepath.Join(dir, "d.xlsx"), "--top", "5")
	if code != 0 || !strings.Contains(out, "ODBC Driver 18") || !strings.Contains(out, "autre(s) écart(s)") {
		t.Fatal(out)
	}
	if st, err := os.Stat(html); err != nil || st.Size() < 5000 {
		t.Fatal("rapport HTML")
	}
	for _, f := range []string{"html", "csv", "xlsx", "json"} {
		if code, out := run(t, "report", b, "--format", f, "-o", filepath.Join(dir, "r."+f)); code != 0 {
			t.Fatal(f, out)
		}
	}
	if code, out := run(t, "focus", "pharmagest.exe", "--compare", a, b); code != 0 || !strings.Contains(out, "msodbcsql18.dll") {
		t.Fatal(out)
	}
	if code, out := run(t, "fleet", dir, "--html", filepath.Join(dir, "parc.html")); code != 0 || !strings.Contains(out, "5 poste(s)") {
		t.Fatal(out)
	}
	if code, out := run(t, "alerts", b); code != 0 || !strings.Contains(out, "CRITIQUE") {
		t.Fatal(out)
	}
	if code, _ := run(t, "inconnue"); code != 7 {
		t.Fatal("code de sortie")
	}
	if code, out := run(t, "snapshot", "--include-keys"); code != 7 {
		t.Fatal("--include-keys sans mot de passe accepté", out)
	}
}

func TestSnapshotStub(t *testing.T) {
	dir := t.TempDir()
	code, out := run(t, "snapshot", "-o", dir+string(os.PathSeparator), "-q", "--password", "x")
	if code != 0 {
		t.Fatal(out)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.releve"))
	if len(files) != 1 {
		t.Fatal("fichier non écrit")
	}
	if code, out := run(t, "report", files[0], "--format", "json", "-o", filepath.Join(dir, "x.json")); code != 3 || !strings.Contains(out, "chiffré") {
		t.Fatal("relevé chiffré lu sans mot de passe", out)
	}
}
