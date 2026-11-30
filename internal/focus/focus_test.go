package focus

import (
	"errors"
	"strings"
	"testing"

	"github.com/maxb1906/releve/internal/pefile"
	"github.com/maxb1906/releve/internal/snapshot"
)

type fakeFS struct {
	imgs  map[string]*pefile.Info
	files map[string]string
}

func (f fakeFS) Exists(p string) bool {
	_, ok := f.imgs[strings.ToLower(p)]
	_, ok2 := f.files[strings.ToLower(p)]
	return ok || ok2
}
func (f fakeFS) Image(p string) (*pefile.Info, error) {
	if i, ok := f.imgs[strings.ToLower(p)]; ok {
		return i, nil
	}
	return nil, errors.New("absent")
}
func (f fakeFS) ReadFile(p string) ([]byte, error) {
	if s, ok := f.files[strings.ToLower(p)]; ok {
		return []byte(s), nil
	}
	return nil, errors.New("absent")
}

func dll(m, v string, imports ...string) *pefile.Info {
	return &pefile.Info{Machine: m, IsDLL: true, Version: v, Imports: imports}
}

func TestAnalyze(t *testing.T) {
	fs := fakeFS{imgs: map[string]*pefile.Info{
		`c:\erp\client.exe`: {Machine: "x86", Imports: []string{"MSVCP140.dll", "kernel32.dll", "api-ms-win-crt-runtime-l1-1-0.dll", "erpcore.dll", "libpq.dll"},
			DelayImports: []string{"msodbcsql18.dll"}, Strings: map[string]string{"CompanyName": "ERP SA"}},
		`c:\erp\msvcp140.dll`:                  dll("x86", "14.0.24215.1", "VCRUNTIME140.dll"),
		`c:\windows\syswow64\msvcp140.dll`:     dll("x86", "14.40.33810.0", "VCRUNTIME140.dll"),
		`c:\windows\syswow64\vcruntime140.dll`: dll("x86", "14.40.33810.0"),
		`c:\windows\syswow64\kernel32.dll`:     dll("x86", "10.0.26100.1"),
		`c:\erp\erpcore.dll`:                   dll("x86", "9.4.2.0", "zlib1.dll"),
		`c:\tools\zlib1.dll`:                   dll("x86", "1.3.1"),
		`c:\pg\bin\libpq.dll`:                  dll("x64", "16.2"),
	}, files: map[string]string{`c:\erp\client.exe.config`: `<configuration><startup><supportedRuntime version="v4.0" sku=".NETFramework,Version=v4.7.2"/></startup></configuration>`}}
	env := Env{SystemRoot: `C:\Windows`, OSArch: "x64", KnownDLLs: map[string]bool{"kernel32.dll": true}, Path: []string{`C:\Tools`, `C:\PG\bin`}, SafeDllSearchMode: true}
	r, err := Analyze(fs, env, `C:\ERP\client.exe`)
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]*Node{}
	for _, n := range r.Flat {
		by[strings.ToLower(n.Name)] = n
	}
	check := func(name, status, via string) {
		t.Helper()
		n := by[name]
		if n == nil {
			t.Fatalf("%s absent", name)
		}
		if n.Status != status || (via != "" && n.Via != via) {
			t.Errorf("%s : status=%s via=%s note=%s", name, n.Status, n.Via, n.Note)
		}
	}
	check("msvcp140.dll", StatusShadowed, "app-dir")
	check("kernel32.dll", StatusKnown, "knowndll")
	check("api-ms-win-crt-runtime-l1-1-0.dll", StatusAPISet, "")
	check("msodbcsql18.dll", StatusMissing, "")
	check("libpq.dll", StatusArch, "")
	check("zlib1.dll", StatusOK, "path:1")
	check("vcruntime140.dll", StatusSystem, "system32")
	if !by["msodbcsql18.dll"].DelayLoad {
		t.Error("delay-load non signalé")
	}
	var vc bool
	for _, q := range r.Requirements {
		if q.Kind == "vcredist" && q.Name == "Visual C++ 2015-2022" {
			vc = true
		}
	}
	if !vc {
		t.Errorf("exigence VC++ absente : %+v", r.Requirements)
	}
	snap := &snapshot.Snapshot{Entities: []snapshot.Entity{{Category: "runtime", Kind: "vcredist", Name: "Visual C++ 2015-2022", Arch: "x86", Version: "14.40"}}}
	for _, q := range Check(r.Requirements, snap) {
		if q.Kind == "vcredist" && q.Status != "ok" {
			t.Errorf("vérification VC++ : %+v", q)
		}
	}
	ents := Entities(r, "")
	if len(ents) < len(r.Flat)+1 || ents[0].Kind != "exe" {
		t.Fatal("entités")
	}
}
