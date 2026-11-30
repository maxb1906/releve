//go:build windows

package software

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

const uninstallPath = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

// ReadUninstall lit toutes les entrées Uninstall accessibles.
func ReadUninstall() ([]UninstallEntry, []collect.Warning) {
	var out []UninstallEntry
	var warns []collect.Warning
	read := func(root registry.Key, path string, view uint32, scope, arch string) {
		k, err := winutil.Open(root, path, view)
		if err != nil {
			return
		}
		defer k.Close()
		for _, name := range k.SubKeys() {
			s, err := k.Sub(name)
			if err != nil {
				continue
			}
			sc, _ := s.Int("SystemComponent")
			wi, _ := s.Int("WindowsInstaller")
			out = append(out, UninstallEntry{
				KeyName: name, DisplayName: s.String("DisplayName"), DisplayVersion: s.String("DisplayVersion"),
				Publisher: s.String("Publisher"), InstallDate: s.String("InstallDate"),
				InstallLocation: s.String("InstallLocation"), UninstallString: s.String("UninstallString"),
				EstimatedSize: s.String("EstimatedSize"), SystemComponent: sc == 1, WindowsInstall: wi == 1,
				ParentKeyName: s.String("ParentKeyName"), ReleaseType: s.String("ReleaseType"),
				Scope: scope, View: arch,
			})
			s.Close()
		}
	}
	read(winutil.HKLM, uninstallPath, winutil.View64, "machine", "x64")
	read(winutil.HKLM, uninstallPath, winutil.View32, "machine", "x86")
	read(winutil.HKCU, uninstallPath, 0, "user", "x64")
	// Autres profils dont la ruche est déjà chargée (HKU\<SID>, hors _Classes et comptes système).
	if hku, err := winutil.Open(winutil.HKU, "", 0); err == nil {
		self := currentSID()
		for _, sid := range hku.SubKeys() {
			if !strings.HasPrefix(sid, "S-1-5-21-") || strings.HasSuffix(sid, "_Classes") || strings.EqualFold(sid, self) {
				continue
			}
			read(winutil.HKU, sid+`\`+uninstallPath, 0, "user:"+sid, "x64")
		}
		hku.Close()
	} else {
		warns = append(warns, collect.Warning{Level: "info", Message: "HKU illisible : profils tiers ignorés"})
	}
	return out, warns
}

func currentSID() string {
	tu, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return ""
	}
	return tu.User.Sid.String()
}

func (Installed) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	entries, warns := ReadUninstall()
	msi, err := msiProducts()
	if err != nil {
		warns = append(warns, collect.Warning{Level: "warn", Message: "API Windows Installer : " + err.Error()})
	}
	ents := Merge(entries, msi)
	// Produits MSI connus de l'API mais sans entrée Uninstall visible (ARPSYSTEMCOMPONENT).
	known := map[string]bool{}
	for _, e := range ents {
		if pc := e.Attr("product_code"); pc != "" {
			known[pc] = true
		}
	}
	for pc, p := range msi {
		if known[pc] || p["name"] == "" {
			continue
		}
		ents = append(ents, snapshot.Entity{
			Key:      snapshot.MakeKey(snapshot.CatSoftware, "installed", p["name"], p["publisher"], p["version"]),
			Category: snapshot.CatSoftware, Kind: "msi", Name: p["name"], Version: p["version"], Publisher: p["publisher"],
			Attrs: map[string]string{"product_code": pc, "hidden": "true", "scope": p["context"], "install_location": p["install_location"], "install_date": p["install_date"]},
		})
	}
	return ents, warns
}

var (
	modmsi                 = windows.NewLazySystemDLL("msi.dll")
	procMsiEnumProductsExW = modmsi.NewProc("MsiEnumProductsExW")
	procMsiGetProductInfoW = modmsi.NewProc("MsiGetProductInfoExW")
)

const (
	msiinstallcontextUsermanaged   = 1
	msiinstallcontextUserunmanaged = 2
	msiinstallcontextMachine       = 4
	msiinstallcontextAll           = 7
	errNoMoreItems                 = 259
	errMoreData                    = 234
)

// msiProducts énumère les produits via MsiEnumProductsEx (lecture seule, sans Win32_Product).
func msiProducts() (map[string]map[string]string, error) {
	if err := procMsiEnumProductsExW.Find(); err != nil {
		return nil, err
	}
	out := map[string]map[string]string{}
	all, _ := windows.UTF16PtrFromString("s-1-1-0") // tous les utilisateurs (« Everyone »), exige souvent l'admin
	if err := msiEnum(all, out); err != nil {
		if err2 := msiEnum(nil, out); err2 != nil {
			return out, err2
		}
	}
	return out, nil
}

func msiEnum(filter *uint16, out map[string]map[string]string) error {
	for idx := uint32(0); idx < 100000; idx++ {
		var code [39]uint16
		var ctxOut uint32
		var sid [256]uint16
		sidLen := uint32(len(sid))
		r, _, _ := procMsiEnumProductsExW.Call(0, uintptr(unsafe.Pointer(filter)), msiinstallcontextAll, uintptr(idx),
			uintptr(unsafe.Pointer(&code[0])), uintptr(unsafe.Pointer(&ctxOut)), uintptr(unsafe.Pointer(&sid[0])), uintptr(unsafe.Pointer(&sidLen)))
		if r == errNoMoreItems {
			break
		}
		if r != 0 {
			if idx == 0 {
				return fmt.Errorf("MsiEnumProductsEx : code %d", r)
			}
			break
		}
		pc := strings.ToUpper(windows.UTF16ToString(code[:]))
		var sidPtr *uint16
		if ctxOut != msiinstallcontextMachine {
			sidPtr = &sid[0]
		}
		get := func(prop string) string { return msiInfo(pc, sidPtr, ctxOut, prop) }
		p := map[string]string{
			"name": get("InstalledProductName"), "version": get("VersionString"), "publisher": get("Publisher"),
			"install_location": get("InstallLocation"), "install_date": get("InstallDate"), "language": get("Language"),
			"package_name": get("PackageName"), "local_package": get("LocalPackage"),
		}
		switch ctxOut {
		case msiinstallcontextMachine:
			p["context"] = "machine"
		case msiinstallcontextUsermanaged:
			p["context"] = "user-managed"
		case msiinstallcontextUserunmanaged:
			p["context"] = "user"
		}
		out[pc] = p
	}
	return nil
}

func msiInfo(pc string, sid *uint16, ctx uint32, prop string) string {
	pcp, _ := windows.UTF16PtrFromString(pc)
	pp, _ := windows.UTF16PtrFromString(prop)
	n := uint32(256)
	for i := 0; i < 2; i++ {
		buf := make([]uint16, n+1)
		n2 := n + 1
		r, _, _ := procMsiGetProductInfoW.Call(uintptr(unsafe.Pointer(pcp)), uintptr(unsafe.Pointer(sid)), uintptr(ctx),
			uintptr(unsafe.Pointer(pp)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n2)))
		if r == 0 {
			return windows.UTF16ToString(buf[:n2])
		}
		if r != errMoreData {
			return ""
		}
		n = n2 + 1
	}
	return ""
}

// ---- AppX / MSIX ----

type appxManifest struct {
	Identity struct {
		Name                  string `xml:"Name,attr"`
		Version               string `xml:"Version,attr"`
		Publisher             string `xml:"Publisher,attr"`
		ProcessorArchitecture string `xml:"ProcessorArchitecture,attr"`
	} `xml:"Identity"`
	Properties struct {
		DisplayName          string `xml:"DisplayName"`
		PublisherDisplayName string `xml:"PublisherDisplayName"`
		Framework            string `xml:"Framework"`
	} `xml:"Properties"`
}

func (Appx) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	var warns []collect.Warning
	type pkg struct{ full, root, scope string }
	var pkgs []pkg
	seen := map[string]bool{}
	// Paquets de l'utilisateur courant.
	const repo = `Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages`
	if k, err := winutil.Open(winutil.HKCU, repo, 0); err == nil {
		for _, full := range k.SubKeys() {
			if s, err := k.Sub(full); err == nil {
				pkgs = append(pkgs, pkg{full, s.String("PackageRootFolder"), "user"})
				seen[strings.ToLower(full)] = true
				s.Close()
			}
		}
		k.Close()
	} else {
		warns = append(warns, collect.Warning{Level: "warn", Message: "dépôt AppX utilisateur illisible : " + err.Error()})
	}
	// Paquets provisionnés pour tous (AppxAllUserStore), visibles surtout en admin.
	const all = `SOFTWARE\Microsoft\Windows\CurrentVersion\Appx\AppxAllUserStore\Applications`
	if k, err := winutil.Open(winutil.HKLM, all, 0); err == nil {
		for _, full := range k.SubKeys() {
			if seen[strings.ToLower(full)] {
				continue
			}
			s, err := k.Sub(full)
			root := ""
			if err == nil {
				root = s.String("Path")
				s.Close()
			}
			if root != "" && strings.HasSuffix(strings.ToLower(root), ".xml") {
				root = filepath.Dir(root)
			}
			pkgs = append(pkgs, pkg{full, root, "all-users"})
		}
		k.Close()
	}
	var out []collect.Entity
	for _, p := range pkgs {
		if ctx.Err() != nil {
			break
		}
		name, ver, arch, pubID := parseFullName(p.full)
		disp, pub, fw := name, "", false
		if p.root != "" {
			if b, err := os.ReadFile(filepath.Join(p.root, "AppxManifest.xml")); err == nil {
				var m appxManifest
				if xml.Unmarshal(b, &m) == nil {
					if m.Properties.DisplayName != "" && !strings.HasPrefix(m.Properties.DisplayName, "ms-resource:") {
						disp = m.Properties.DisplayName
					}
					if m.Properties.PublisherDisplayName != "" && !strings.HasPrefix(m.Properties.PublisherDisplayName, "ms-resource:") {
						pub = m.Properties.PublisherDisplayName
					}
					fw = strings.EqualFold(m.Properties.Framework, "true")
				}
			}
		}
		attrs := map[string]string{"package_full_name": p.full, "package_name": name, "publisher_id": pubID, "scope": p.scope}
		if p.root != "" {
			attrs["install_location"] = p.root
		}
		if IsSystemAppx(name, fw, p.root) {
			attrs["system"] = "true"
		}
		if fw {
			attrs["framework"] = "true"
		}
		out = append(out, collect.Entity{
			Key:      snapshot.MakeKey(snapshot.CatSoftware, "appx", name, arch, ver),
			Category: snapshot.CatSoftware, Kind: "appx", Name: disp, Version: ver, Publisher: pub, Arch: arch, Attrs: attrs,
		})
	}
	return out, warns
}

// parseFullName découpe Nom_Version_Arch_ResourceId_PublisherId.
func parseFullName(full string) (name, ver, arch, pub string) {
	parts := strings.Split(full, "_")
	if len(parts) >= 5 {
		return parts[0], parts[1], parts[2], parts[len(parts)-1]
	}
	return full, "", "", ""
}

// ---- Gestionnaires de paquets ----

type nuspec struct {
	Metadata struct {
		ID      string `xml:"id"`
		Version string `xml:"version"`
		Title   string `xml:"title"`
		Authors string `xml:"authors"`
	} `xml:"metadata"`
}

func (PkgMgr) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	var out []collect.Entity
	var warns []collect.Warning
	// Chocolatey.
	choco := os.Getenv("ChocolateyInstall")
	if choco == "" {
		choco = filepath.Join(os.Getenv("ProgramData"), "chocolatey")
	}
	if dirs, err := os.ReadDir(filepath.Join(choco, "lib")); err == nil {
		for _, d := range dirs {
			if !d.IsDir() {
				continue
			}
			b, err := os.ReadFile(filepath.Join(choco, "lib", d.Name(), d.Name()+".nuspec"))
			if err != nil {
				continue
			}
			var n nuspec
			if xml.Unmarshal(b, &n) != nil || n.Metadata.ID == "" {
				continue
			}
			out = append(out, collect.Entity{
				Key:      snapshot.MakeKey(snapshot.CatSoftware, "choco", n.Metadata.ID),
				Category: snapshot.CatSoftware, Kind: "choco", Name: n.Metadata.ID, Version: n.Metadata.Version,
				Publisher: n.Metadata.Authors, Attrs: map[string]string{"title": n.Metadata.Title, "manager": "chocolatey"},
			})
		}
	}
	// Scoop (utilisateur et global).
	for _, root := range []struct{ dir, scope string }{
		{envOr("SCOOP", filepath.Join(os.Getenv("USERPROFILE"), "scoop")), "user"},
		{envOr("SCOOP_GLOBAL", filepath.Join(os.Getenv("ProgramData"), "scoop")), "global"},
	} {
		apps, err := os.ReadDir(filepath.Join(root.dir, "apps"))
		if err != nil {
			continue
		}
		for _, a := range apps {
			if !a.IsDir() || a.Name() == "scoop" {
				continue
			}
			var m struct {
				Version  string `json:"version"`
				Homepage string `json:"homepage"`
			}
			b, err := os.ReadFile(filepath.Join(root.dir, "apps", a.Name(), "current", "manifest.json"))
			if err == nil {
				_ = json.Unmarshal(b, &m)
			}
			out = append(out, collect.Entity{
				Key:      snapshot.MakeKey(snapshot.CatSoftware, "scoop", root.scope, a.Name()),
				Category: snapshot.CatSoftware, Kind: "scoop", Name: a.Name(), Version: m.Version,
				Attrs: map[string]string{"manager": "scoop", "scope": root.scope, "homepage": m.Homepage},
			})
		}
	}
	// winget : la base installed.db est en SQLite ; on signale sa présence (lecture v2).
	wg := filepath.Join(os.Getenv("LOCALAPPDATA"), `Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState`)
	if _, err := os.Stat(wg); err == nil {
		warns = append(warns, collect.Warning{Level: "info", Message: "winget présent : provenance winget non détaillée (les logiciels apparaissent via les entrées Uninstall)"})
	}
	return out, warns
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
