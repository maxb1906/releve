// Package software relève les logiciels installés : entrées Uninstall (Win32/MSI),
// API Windows Installer, paquets AppX/MSIX, gestionnaires de paquets et
// exécutables portables (scan borné).
package software

import (
	"regexp"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
)

// Collecteurs exposés.
func Collectors() []collect.Collector {
	return []collect.Collector{Installed{}, Appx{}, PkgMgr{}, Portable{}}
}

// Installed : clés Uninstall HKLM 64/32 + HKCU + HKU chargées, enrichies par l'API MSI.
type Installed struct{}

func (Installed) Name() string     { return "software.installed" }
func (Installed) NeedsAdmin() bool { return false }

// Appx : paquets Store / MSIX.
type Appx struct{}

func (Appx) Name() string     { return "software.appx" }
func (Appx) NeedsAdmin() bool { return false }

// PkgMgr : Chocolatey, Scoop, winget.
type PkgMgr struct{}

func (PkgMgr) Name() string     { return "software.pkgmgr" }
func (PkgMgr) NeedsAdmin() bool { return false }

// Portable : exécutables hors installation.
type Portable struct{}

func (Portable) Name() string     { return "software.portable" }
func (Portable) NeedsAdmin() bool { return false }

// DefaultTimeout : le scan disque peut être long.
func (Portable) DefaultTimeout() time.Duration { return 120 * time.Second }

// UninstallEntry est une entrée brute de clé Uninstall.
type UninstallEntry struct {
	KeyName         string
	DisplayName     string
	DisplayVersion  string
	Publisher       string
	InstallDate     string
	InstallLocation string
	UninstallString string
	EstimatedSize   string
	SystemComponent bool
	ParentKeyName   string
	ReleaseType     string
	WindowsInstall  bool
	Scope           string // machine, user, user:<sid>
	View            string // x64, x86
}

var guidRe = regexp.MustCompile(`^\{[0-9A-Fa-f-]{36}\}$`)

// IsMSI indique si l'entrée correspond à un produit MSI.
func (u UninstallEntry) IsMSI() bool { return u.WindowsInstall || guidRe.MatchString(u.KeyName) }

// Hidden indique une entrée normalement masquée d'appwiz.cpl (composant système, mise à jour).
func (u UninstallEntry) Hidden() bool {
	return u.SystemComponent || u.ParentKeyName != "" ||
		strings.EqualFold(u.ReleaseType, "Update") || strings.EqualFold(u.ReleaseType, "Hotfix") ||
		strings.EqualFold(u.ReleaseType, "Security Update")
}

// Merge fusionne et dédoublonne les entrées par DisplayName + DisplayVersion + éditeur,
// et produit les entités. msi indexe les détails de l'API MSI par code produit.
func Merge(entries []UninstallEntry, msi map[string]map[string]string) []snapshot.Entity {
	type acc struct {
		e      snapshot.Entity
		scopes map[string]bool
		views  map[string]bool
	}
	byID := map[string]*acc{}
	var order []string
	for _, u := range entries {
		name := strings.TrimSpace(u.DisplayName)
		if name == "" {
			continue
		}
		ver := strings.TrimSpace(u.DisplayVersion)
		pub := strings.TrimSpace(u.Publisher)
		id := strings.ToLower(name + "|" + ver + "|" + pub)
		a, ok := byID[id]
		if !ok {
			kind := "win32"
			if u.IsMSI() {
				kind = "msi"
			}
			attrs := map[string]string{}
			set := func(k, v string) {
				if strings.TrimSpace(v) != "" {
					attrs[k] = strings.TrimSpace(v)
				}
			}
			set("install_date", u.InstallDate)
			set("install_location", u.InstallLocation)
			set("uninstall_key", u.KeyName)
			set("estimated_size_kb", u.EstimatedSize)
			if u.Hidden() {
				attrs["hidden"] = "true"
			}
			if u.IsMSI() {
				pc := strings.ToUpper(u.KeyName)
				attrs["product_code"] = pc
				for k, v := range msi[pc] {
					set("msi_"+k, v)
				}
			}
			a = &acc{
				e: snapshot.Entity{
					Key:      snapshot.MakeKey(snapshot.CatSoftware, "installed", name, pub, ver),
					Category: snapshot.CatSoftware, Kind: kind, Name: name, Version: ver, Publisher: pub,
					Attrs: attrs,
				},
				scopes: map[string]bool{}, views: map[string]bool{},
			}
			byID[id] = a
			order = append(order, id)
		}
		a.scopes[u.Scope] = true
		a.views[u.View] = true
		if a.e.Attrs["install_location"] == "" && u.InstallLocation != "" {
			a.e.Attrs["install_location"] = u.InstallLocation
		}
	}
	out := make([]snapshot.Entity, 0, len(order))
	for _, id := range order {
		a := byID[id]
		a.e.Attrs["scope"] = joinKeys(a.scopes)
		switch {
		case a.views["x64"] && a.views["x86"]:
			a.e.Arch = "x64+x86"
		case a.views["x86"]:
			a.e.Arch = "x86"
		case a.views["x64"]:
			a.e.Arch = "x64"
		}
		out = append(out, a.e)
	}
	return out
}

func joinKeys(m map[string]bool) string {
	var ks []string
	for k := range m {
		if k != "" {
			ks = append(ks, k)
		}
	}
	sortStrings(ks)
	return strings.Join(ks, ",")
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

// IsSystemAppx indique un paquet système/framework masqué par défaut.
func IsSystemAppx(name string, isFramework bool, root string) bool {
	if isFramework {
		return true
	}
	l := strings.ToLower(name)
	if strings.Contains(strings.ToLower(root), `\systemapps\`) {
		return true
	}
	for _, p := range []string{"microsoft.windows.", "microsoft.net.", "microsoft.vclibs", "microsoft.ui.xaml",
		"microsoft.services.store", "windows.", "microsoftwindows.", "microsoft.directxruntime", "microsoft.winappruntime",
		"microsoft.windowsappruntime", "microsoft.aad.", "microsoft.accountscontrol", "microsoft.lockapp",
		"microsoft.ecapp", "microsoft.creddialoghost", "microsoft.asynctextservice", "microsoft.bioenrollment",
		"ncsiuwpapp", "microsoft.xboxgamecallableui", "microsoft.desktopappinstaller", "microsoft.storepurchaseapp",
		"microsoft.windowsstore", "microsoft.secure", "1527c705-839a-4832-9118-54d4bd6a0c89", "c5e2524a-ea46-4f67-841f-6a9465d9d515",
		"e2a4f912-2574-4a75-9bb0-0d023378592b", "f46d4000-fd22-4db4-ac8e-4e1ddde828fe"} {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}
