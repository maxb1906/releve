package pefile

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// modFile localise un fichier PE fourni par une dépendance du module (pas de binaire versionné ici).
func modFile(t *testing.T, mod, rel string) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", mod).Output()
	if err != nil {
		t.Skipf("module %s introuvable : %v", mod, err)
	}
	p := filepath.Join(strings.TrimSpace(string(out)), rel)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("fichier de test absent : %s", p)
	}
	return p
}

func TestWebView2Loader(t *testing.T) {
	for arch, want := range map[string]string{"x64": "x64", "x86": "x86", "arm64": "arm64"} {
		p := modFile(t, "github.com/wailsapp/go-webview2", "webviewloader/"+arch+"/WebView2Loader.dll")
		info, err := Open(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Machine != want || !info.IsDLL {
			t.Errorf("%s : machine=%s dll=%v", arch, info.Machine, info.IsDLL)
		}
		if info.Version == "" || !strings.HasPrefix(info.Version, "1.") {
			t.Errorf("%s : version=%q", arch, info.Version)
		}
		if info.Strings["CompanyName"] != "Microsoft Corporation" {
			t.Errorf("%s : CompanyName=%q", arch, info.Strings["CompanyName"])
		}
		if len(info.Imports) == 0 {
			t.Errorf("%s : aucun import", arch)
		}
		if !info.HasSignature {
			t.Errorf("%s : signature non détectée", arch)
		}
		t.Logf("%s %s imports=%v delay=%v", arch, info.Version, info.Imports, info.DelayImports)
	}
}

func TestSignedExe(t *testing.T) {
	p := modFile(t, "golang.org/x/sys", "windows/testdata/ev-signed-file.exe")
	info, err := Open(p)
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasSignature || info.IsDLL {
		t.Fatalf("%+v", info)
	}
}

func TestParseManifest(t *testing.T) {
	m := ParseManifest(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
 <dependency><dependentAssembly>
  <assemblyIdentity type="win32" name="Microsoft.VC90.CRT" version="9.0.21022.8" processorArchitecture="x86" publicKeyToken="1fc8b3b9a1e18e3b"/>
 </dependentAssembly></dependency>
 <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3"><security><requestedPrivileges>
  <requestedExecutionLevel level="asInvoker" uiAccess="false"/></requestedPrivileges></security></trustInfo>
 <application xmlns="urn:schemas-microsoft-com:asm.v3"><windowsSettings>
  <activeCodePage xmlns="http://schemas.microsoft.com/SMI/2019/WindowsSettings">UTF-8</activeCodePage>
 </windowsSettings></application>
</assembly>`)
	if len(m.Dependencies) != 1 || m.Dependencies[0].Name != "Microsoft.VC90.CRT" || m.ExecutionLevel != "asInvoker" || m.ActiveCodePage != "UTF-8" {
		t.Fatalf("%+v", m)
	}
}

func TestSigner(t *testing.T) {
	p := modFile(t, "github.com/wailsapp/go-webview2", "webviewloader/x64/WebView2Loader.dll")
	s, err := Signer(p)
	if err != nil || s != "Microsoft Corporation" {
		t.Fatalf("signataire=%q err=%v", s, err)
	}
	p = modFile(t, "golang.org/x/sys", "windows/testdata/ev-signed-file.exe")
	s, err = Signer(p)
	t.Logf("ev-signed : %q %v", s, err)
	if err != nil || s == "" {
		t.Fatal("signataire EV non lu")
	}
}
