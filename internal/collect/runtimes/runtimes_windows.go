//go:build windows

package runtimes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/collect/software"
	"github.com/maxb1906/releve/internal/pefile"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vers"
	"github.com/maxb1906/releve/internal/winutil"
)

type acc struct {
	out   []collect.Entity
	warns []collect.Warning
}

func (a *acc) add(kind, name, version, arch string, keyParts []string, attrs map[string]string) {
	for k, v := range attrs {
		if strings.TrimSpace(v) == "" {
			delete(attrs, k)
		}
	}
	parts := append([]string{snapshot.CatRuntime, kind}, keyParts...)
	a.out = append(a.out, collect.Entity{
		Key: snapshot.MakeKey(parts...), Category: snapshot.CatRuntime, Kind: kind,
		Name: name, Version: version, Arch: arch, Attrs: attrs,
	})
}

func (a *acc) warn(format string, args ...any) {
	a.warns = append(a.warns, collect.Warning{Level: "warn", Message: fmt.Sprintf(format, args...)})
}

func (Collector) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	a := &acc{}
	uninst, _ := software.ReadUninstall()
	steps := []func(*acc, []software.UninstallEntry){
		java, dotnetFramework, dotnetCore, vcRedist, browsers, vbaPowershell, python, node, crystal, pathWinners,
	}
	for _, s := range steps {
		if ctx.Err() != nil {
			a.warn("collecte interrompue : %v", ctx.Err())
			break
		}
		func() {
			defer func() {
				if p := recover(); p != nil {
					a.warns = append(a.warns, collect.Warning{Level: "error", Message: fmt.Sprintf("étape en échec : %v", p)})
				}
			}()
			s(a, uninst)
		}()
	}
	return a.out, a.warns
}

// ---- Java ----

type javaHome struct {
	home, source string
}

func java(a *acc, _ []software.UninstallEntry) {
	homes := map[string]*javaHome{}
	addHome := func(h, src string) {
		h = strings.TrimSpace(strings.Trim(h, `"`))
		if h == "" {
			return
		}
		h = strings.TrimSuffix(strings.TrimSuffix(h, `\`), `\bin`)
		if !winutil.Exists(filepath.Join(h, "bin", "java.exe")) {
			return
		}
		n := winutil.NormPath(h)
		if _, ok := homes[n]; !ok {
			homes[n] = &javaHome{home: h, source: src}
		}
	}
	for _, v := range winutil.Views {
		for _, base := range []string{`SOFTWARE\JavaSoft\Java Runtime Environment`, `SOFTWARE\JavaSoft\JRE`, `SOFTWARE\JavaSoft\Java Development Kit`, `SOFTWARE\JavaSoft\JDK`} {
			k, err := winutil.Open(winutil.HKLM, base, v.Flag)
			if err != nil {
				continue
			}
			for _, ver := range k.SubKeys() {
				if s, err := k.Sub(ver); err == nil {
					addHome(s.String("JavaHome"), "registre JavaSoft")
					s.Close()
				}
			}
			k.Close()
		}
		// Temurin, Microsoft, Zulu, Corretto, Liberica.
		for _, base := range []string{`SOFTWARE\Eclipse Adoptium`, `SOFTWARE\Eclipse Foundation`, `SOFTWARE\AdoptOpenJDK`, `SOFTWARE\Microsoft\JDK`, `SOFTWARE\Azul Systems\Zulu`, `SOFTWARE\Amazon Corretto`, `SOFTWARE\BellSoft\Liberica`} {
			walkJava(base, v.Flag, 0, addHome)
		}
	}
	for _, pf := range winutil.ProgramFiles() {
		for _, vendor := range []string{"Java", "Eclipse Adoptium", "Eclipse Foundation", "AdoptOpenJDK", "Zulu", "Amazon Corretto", "Microsoft", "BellSoft", "Semeru", "RedHat", "OpenJDK"} {
			dirs, err := os.ReadDir(filepath.Join(pf, vendor))
			if err != nil {
				continue
			}
			for _, d := range dirs {
				if d.IsDir() {
					addHome(filepath.Join(pf, vendor, d.Name()), "dossier connu")
				}
			}
		}
	}
	javaHomeEnv := os.Getenv("JAVA_HOME")
	if jh := winutil.Expand(getEnvCI(winutil.SystemEnv(), "JAVA_HOME")); jh != "" {
		javaHomeEnv = jh
	}
	if jh := winutil.Expand(getEnvCI(winutil.UserEnv(), "JAVA_HOME")); jh != "" {
		javaHomeEnv = jh
	}
	addHome(javaHomeEnv, "JAVA_HOME")
	inPath := winutil.FindInPath("java.exe")
	for _, p := range inPath {
		real := resolveJavaPath(p)
		addHome(filepath.Dir(filepath.Dir(real)), "PATH")
	}
	rank := map[string]int{}
	for i, p := range inPath {
		h := winutil.NormPath(filepath.Dir(filepath.Dir(resolveJavaPath(p))))
		if _, ok := rank[h]; !ok {
			rank[h] = i + 1
		}
	}
	for n, h := range homes {
		ver, impl, kind := "", "", "jre"
		if b, err := os.ReadFile(filepath.Join(h.home, "release")); err == nil {
			r := ParseJavaRelease(string(b))
			ver, impl = r["JAVA_VERSION"], r["IMPLEMENTOR"]
		}
		exe := filepath.Join(h.home, "bin", "java.exe")
		info, _ := pefile.Open(exe)
		if ver == "" && info != nil {
			ver = info.Strings["ProductVersion"]
			if ver == "" {
				ver = info.Version
			}
		}
		if impl == "" && info != nil {
			impl = info.Strings["CompanyName"]
		}
		if winutil.Exists(filepath.Join(h.home, "bin", "javac.exe")) {
			kind = "jdk"
		}
		arch := ""
		if info != nil {
			arch = info.Machine
		}
		vendor := JavaVendor(impl, h.home)
		major := vers.JavaMajor(ver)
		attrs := map[string]string{"home": h.home, "vendor": vendor, "type": kind, "source": h.source}
		if r, ok := rank[n]; ok {
			attrs["path_rank"] = strconv.Itoa(r)
			if r == minRank(rank) {
				attrs["wins_path"] = "true"
			}
		}
		if winutil.NormPath(javaHomeEnv) == n {
			attrs["java_home"] = "true"
		}
		a.add("java", fmt.Sprintf("Java %d %s (%s)", major, strings.ToUpper(kind), vendor), ver, arch, []string{arch, vendor, strconv.Itoa(major), ver}, attrs)
	}
	if len(inPath) > 0 {
		real := resolveJavaPath(inPath[0])
		ver := ""
		if b, err := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(real)), "release")); err == nil {
			ver = ParseJavaRelease(string(b))["JAVA_VERSION"]
		}
		if ver == "" {
			ver = winutil.FileVersion(real)
		}
		a.add("path-winner", "java.exe (PATH)", ver, "", []string{"java"}, map[string]string{"path": inPath[0], "target": real, "occurrences": strconv.Itoa(len(inPath))})
	}
}

func minRank(m map[string]int) int {
	min := 1 << 30
	for _, v := range m {
		if v < min {
			min = v
		}
	}
	return min
}

// resolveJavaPath suit les liens de C:\ProgramData\Oracle\Java\javapath.
func resolveJavaPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func walkJava(base string, view uint32, depth int, add func(string, string)) {
	k, err := winutil.Open(winutil.HKLM, base, view)
	if err != nil {
		return
	}
	defer k.Close()
	for _, name := range []string{"Path", "InstallationPath", "JavaHome", "InstallLocation"} {
		if v := k.String(name); v != "" {
			add(v, "registre "+base)
		}
	}
	if depth >= 4 {
		return
	}
	for _, s := range k.SubKeys() {
		if s == "MSI" {
			if mk, err := k.Sub("MSI"); err == nil {
				add(mk.String("Path"), "registre "+base)
				mk.Close()
			}
			continue
		}
		walkJava(base+`\`+s, view, depth+1, add)
	}
}

func getEnvCI(m map[string]string, name string) string {
	for k, v := range m {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

// ---- .NET ----

func dotnetFramework(a *acc, _ []software.UninstallEntry) {
	const ndp = `SOFTWARE\Microsoft\NET Framework Setup\NDP`
	if k, err := winutil.Open(winutil.HKLM, ndp+`\v4\Full`, winutil.View64); err == nil {
		if rel, ok := k.Int("Release"); ok {
			a.add("dotnetfx", ".NET Framework 4", DotNetFrameworkFromRelease(rel), "", []string{"4"},
				map[string]string{"release": strconv.FormatUint(rel, 10), "build": k.String("Version")})
		}
		k.Close()
	}
	for _, v := range []struct{ key, label string }{{`v3.5`, "3.5"}, {`v3.0`, "3.0"}, {`v2.0.50727`, "2.0"}} {
		k, err := winutil.Open(winutil.HKLM, ndp+`\`+v.key, winutil.View64)
		if err != nil {
			continue
		}
		if inst, _ := k.Int("Install"); inst == 1 {
			sp := k.String("SP")
			a.add("dotnetfx", ".NET Framework "+v.label, k.String("Version"), "", []string{v.label}, map[string]string{"sp": sp})
		}
		k.Close()
	}
}

func dotnetCore(a *acc, _ []software.UninstallEntry) {
	type root struct{ dir, arch string }
	var roots []root
	pf := os.Getenv("ProgramW6432")
	if pf == "" {
		pf = os.Getenv("ProgramFiles")
	}
	native := winutil.NativeArch()
	roots = append(roots, root{filepath.Join(pf, "dotnet"), native})
	if native == "arm64" {
		roots = append(roots, root{filepath.Join(pf, "dotnet", "x64"), "x64"})
	}
	if pf86 := os.Getenv("ProgramFiles(x86)"); pf86 != "" {
		roots = append(roots, root{filepath.Join(pf86, "dotnet"), "x86"})
	}
	// Emplacements déclarés (installations personnalisées).
	for _, v := range winutil.Views {
		if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\dotnet\Setup\InstalledVersions`, v.Flag); err == nil {
			for _, arch := range k.SubKeys() {
				if s, err := k.Sub(arch); err == nil {
					if loc := s.String("InstallLocation"); loc != "" {
						roots = append(roots, root{loc, arch})
					}
					s.Close()
				}
			}
			k.Close()
		}
	}
	seen := map[string]bool{}
	for _, r := range roots {
		nr := winutil.NormPath(r.dir)
		if seen[nr] {
			continue
		}
		seen[nr] = true
		fws, err := os.ReadDir(filepath.Join(r.dir, "shared"))
		if err != nil {
			continue
		}
		for _, fw := range fws {
			if !fw.IsDir() {
				continue
			}
			vs, _ := os.ReadDir(filepath.Join(r.dir, "shared", fw.Name()))
			for _, v := range vs {
				if !v.IsDir() || vers.Major(v.Name()) < 0 {
					continue
				}
				a.add("dotnet", fw.Name(), v.Name(), r.arch, []string{fw.Name(), r.arch, v.Name()},
					map[string]string{"path": filepath.Join(r.dir, "shared", fw.Name(), v.Name()), "band": vers.MajorMinor(v.Name())})
			}
		}
		if sdks, err := os.ReadDir(filepath.Join(r.dir, "sdk")); err == nil {
			for _, s := range sdks {
				if s.IsDir() && vers.Major(s.Name()) > 0 {
					a.add("dotnet-sdk", ".NET SDK", s.Name(), r.arch, []string{r.arch, s.Name()}, map[string]string{"path": filepath.Join(r.dir, "sdk", s.Name())})
				}
			}
		}
	}
}

// ---- Visual C++ ----

func vcRedist(a *acc, uninst []software.UninstallEntry) {
	type vc struct {
		ver  string
		name string
	}
	best := map[string]vc{}
	for _, u := range uninst {
		fam, arch, ok := ParseVCRedist(u.DisplayName)
		if !ok {
			continue
		}
		k := fam + "|" + arch
		cur, exists := best[k]
		// On préfère l'entrée « Redistributable » (le bundle) aux sous-composants.
		isBundle := strings.Contains(strings.ToLower(u.DisplayName), "redistributable")
		if !exists || (isBundle && !strings.Contains(strings.ToLower(cur.name), "redistributable")) || (isBundle == strings.Contains(strings.ToLower(cur.name), "redistributable") && vers.Compare(u.DisplayVersion, cur.ver) > 0) {
			best[k] = vc{u.DisplayVersion, u.DisplayName}
		}
	}
	// VC\Runtimes (14.x) fait foi pour 2015-2022.
	for _, arch := range []string{"x64", "x86", "arm64"} {
		for _, v := range winutil.Views {
			k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\VisualStudio\14.0\VC\Runtimes\`+arch, v.Flag)
			if err != nil {
				continue
			}
			if inst, _ := k.Int("Installed"); inst == 1 {
				ver := strings.TrimPrefix(k.String("Version"), "v")
				cur := best["2015-2022|"+arch]
				if vers.Compare(ver, cur.ver) > 0 {
					best["2015-2022|"+arch] = vc{ver, cur.name}
				}
			}
			k.Close()
			break
		}
	}
	for k, v := range best {
		fam, arch, _ := strings.Cut(k, "|")
		a.add("vcredist", "Visual C++ "+fam, v.ver, arch, []string{fam, arch}, map[string]string{"uninstall_name": v.name})
	}
	// Version réelle des DLL chargées par les applications.
	native := winutil.NativeArch()
	for _, d := range []struct{ dir, arch string }{{winutil.System32(), native}, {winutil.SysWOW64(), "x86"}} {
		for _, dll := range []string{"vcruntime140.dll", "msvcp140.dll", "vcruntime140_1.dll"} {
			p := filepath.Join(d.dir, dll)
			if !winutil.Exists(p) {
				continue
			}
			a.add("vcruntime-dll", dll, winutil.FileVersion(p), d.arch, []string{dll, d.arch}, map[string]string{"path": p})
		}
	}
}

// ---- Navigateurs ----

func browsers(a *acc, _ []software.UninstallEntry) {
	type b struct {
		name, clientsKey, guid, appPath string
	}
	list := []b{
		{"Google Chrome", `SOFTWARE\Google\Update\Clients`, `{8A69D345-D564-463c-AFF1-A69D9E530F96}`, "chrome.exe"},
		{"Microsoft Edge", `SOFTWARE\Microsoft\EdgeUpdate\Clients`, `{56EB18F8-B008-4CBD-B6D2-8C97FE7E9062}`, "msedge.exe"},
		{"WebView2 Runtime", `SOFTWARE\Microsoft\EdgeUpdate\Clients`, `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`, ""},
		{"Brave", `SOFTWARE\BraveSoftware\Update\Clients`, `{AFE6A462-C574-4B8A-AF43-4CC60DF4563B}`, "brave.exe"},
	}
	for _, br := range list {
		ver, scope := "", ""
		for _, try := range []struct {
			root  registry.Key
			view  uint32
			scope string
		}{{winutil.HKLM, winutil.View32, "machine"}, {winutil.HKLM, winutil.View64, "machine"}, {winutil.HKCU, 0, "user"}} {
			if v, ok := winutil.ReadValue(try.root, br.clientsKey+`\`+br.guid, "pv", try.view); ok && v != "" && v != "0.0.0.0" {
				ver, scope = v, try.scope
				break
			}
		}
		path := ""
		if br.appPath != "" {
			for _, root := range []registry.Key{winutil.HKLM, winutil.HKCU} {
				if p, ok := winutil.ReadValue(root, `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`+br.appPath, "", 0); ok && p != "" {
					path = strings.Trim(p, `"`)
					break
				}
			}
			if ver == "" && path != "" {
				ver = winutil.FileVersion(path)
			}
		}
		if ver == "" {
			continue
		}
		kind := "browser"
		if br.name == "WebView2 Runtime" {
			kind = "webview2"
		}
		a.add(kind, br.name, ver, "", []string{br.name}, map[string]string{"scope": scope, "path": path})
	}
	// Firefox.
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Mozilla\Mozilla Firefox`, v.Flag)
		if err != nil {
			continue
		}
		cur := k.String("CurrentVersion")
		k.Close()
		if cur != "" {
			ver, _, _ := strings.Cut(cur, " ")
			path, _ := winutil.ReadValue(winutil.HKLM, `SOFTWARE\Mozilla\Mozilla Firefox\`+cur+`\Main`, "PathToExe", v.Flag)
			a.add("browser", "Mozilla Firefox", ver, v.Arch, []string{"mozilla firefox"}, map[string]string{"channel": cur, "path": path})
			break
		}
	}
}

// ---- VBA, PowerShell ----

func vbaPowershell(a *acc, _ []software.UninstallEntry) {
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\VBA`, v.Flag)
		if err != nil {
			continue
		}
		for _, name := range []string{"Vbe7DllPath", "Vbe6DllPath"} {
			p := k.String(name)
			if p == "" {
				continue
			}
			label := "VBA 7"
			if name == "Vbe6DllPath" {
				label = "VBA 6"
			}
			a.add("vba", label, winutil.FileVersion(p), v.Arch, []string{label, v.Arch}, map[string]string{"path": p})
		}
		k.Close()
	}
	if ver, ok := winutil.ReadValue(winutil.HKLM, `SOFTWARE\Microsoft\PowerShell\3\PowerShellEngine`, "PowerShellVersion", winutil.View64); ok {
		a.add("powershell", "Windows PowerShell", ver, "", []string{"windows"}, nil)
	} else if ver, ok := winutil.ReadValue(winutil.HKLM, `SOFTWARE\Microsoft\PowerShell\1\PowerShellEngine`, "PowerShellVersion", winutil.View64); ok {
		a.add("powershell", "Windows PowerShell", ver, "", []string{"windows"}, nil)
	}
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\PowerShellCore\InstalledVersions`, v.Flag)
		if err != nil {
			continue
		}
		for _, g := range k.SubKeys() {
			if s, err := k.Sub(g); err == nil {
				ver := s.String("SemanticVersion")
				loc := s.String("InstallLocation")
				if ver != "" {
					a.add("powershell", "PowerShell 7", ver, v.Arch, []string{"core", v.Arch, ver}, map[string]string{"path": loc})
				}
				s.Close()
			}
		}
		k.Close()
	}
}

// ---- Python, Node ----

func python(a *acc, _ []software.UninstallEntry) {
	seen := map[string]bool{}
	for _, root := range []struct {
		k     registry.Key
		scope string
	}{{winutil.HKLM, "machine"}, {winutil.HKCU, "user"}} {
		for _, v := range winutil.Views {
			k, err := winutil.Open(root.k, `SOFTWARE\Python\PythonCore`, v.Flag)
			if err != nil {
				continue
			}
			for _, tag := range k.SubKeys() {
				s, err := k.Sub(tag + `\InstallPath`)
				if err != nil {
					continue
				}
				dir := s.String("")
				exe := s.String("ExecutablePath")
				s.Close()
				if exe == "" && dir != "" {
					exe = filepath.Join(dir, "python.exe")
				}
				if exe == "" || seen[winutil.NormPath(exe)] || !winutil.Exists(exe) {
					continue
				}
				seen[winutil.NormPath(exe)] = true
				ver, _ := winutil.ReadValue(root.k, `SOFTWARE\Python\PythonCore\`+tag, "Version", v.Flag)
				if ver == "" {
					ver = winutil.FileVersion(exe)
				}
				arch := "x64"
				if strings.HasSuffix(tag, "-32") {
					arch = "x86"
				} else if strings.HasSuffix(tag, "-arm64") {
					arch = "arm64"
				}
				a.add("python", "Python "+vers.MajorMinor(ver), ver, arch, []string{arch, tag, root.scope}, map[string]string{"path": exe, "scope": root.scope})
			}
			k.Close()
		}
	}
}

func node(a *acc, _ []software.UninstallEntry) {
	if dir, ok := winutil.ReadValue(winutil.HKLM, `SOFTWARE\Node.js`, "InstallPath", winutil.View64); ok && dir != "" {
		exe := filepath.Join(dir, "node.exe")
		if winutil.Exists(exe) {
			info, _ := pefile.Open(exe)
			ver := winutil.FileVersion(exe)
			arch := ""
			if info != nil {
				arch = info.Machine
				if pv := info.Strings["ProductVersion"]; pv != "" {
					ver = strings.TrimPrefix(pv, "v")
				}
			}
			a.add("node", "Node.js", ver, arch, []string{"machine"}, map[string]string{"path": exe})
		}
	}
}

// ---- Crystal Reports et autres runtimes métier repérés via Uninstall ----

func crystal(a *acc, uninst []software.UninstallEntry) {
	for _, u := range uninst {
		l := strings.ToLower(u.DisplayName)
		switch {
		case strings.Contains(l, "crystal reports") && (strings.Contains(l, "runtime") || strings.Contains(l, "visual studio")):
			a.add("crystal", u.DisplayName, u.DisplayVersion, u.View, []string{u.DisplayName, u.View}, map[string]string{"publisher": u.Publisher})
		case strings.Contains(l, "access database engine") || strings.Contains(l, "access runtime"):
			a.add("access-engine", u.DisplayName, u.DisplayVersion, u.View, []string{u.DisplayName, u.View}, nil)
		case strings.Contains(l, "sql server") && (strings.Contains(l, "native client") || strings.Contains(l, "ole db driver") || strings.Contains(l, "odbc driver")):
			a.add("sqlclient", u.DisplayName, u.DisplayVersion, u.View, []string{u.DisplayName, u.View}, nil)
		}
	}
}

func pathWinners(a *acc, _ []software.UninstallEntry) {
	for _, exe := range []string{"python.exe", "node.exe", "dotnet.exe", "pwsh.exe", "git.exe", "perl.exe", "php.exe"} {
		all := winutil.FindInPath(exe)
		if len(all) == 0 {
			continue
		}
		attrs := map[string]string{"path": all[0], "occurrences": strconv.Itoa(len(all))}
		if strings.Contains(strings.ToLower(all[0]), `\windowsapps\`) {
			attrs["store_alias"] = "true"
		}
		if len(all) > 1 {
			attrs["others"] = strings.Join(all[1:], ";")
		}
		a.add("path-winner", exe+" (PATH)", winutil.FileVersion(all[0]), "", []string{strings.TrimSuffix(exe, ".exe")}, attrs)
	}
}
