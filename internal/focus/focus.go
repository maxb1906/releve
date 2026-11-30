// Package focus explique pourquoi un exécutable se comporte différemment d'un poste
// à l'autre : il lit récursivement ses imports PE (y compris delay-load), simule
// l'ordre de recherche des DLL de Windows et relève la DLL résolue, son chemin et sa version.
//
// La simulation est une ESTIMATION EXPLICATIVE : manifestes SxS, SetDllDirectory,
// AddDllDirectory et chargements dynamiques (LoadLibrary) ne sont pas observables statiquement.
package focus

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/maxb1906/releve/internal/pefile"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vers"
	"github.com/maxb1906/releve/internal/winutil"
)

// FS abstrait le système de fichiers (réel sous Windows, simulé dans les tests).
type FS interface {
	Exists(path string) bool
	Image(path string) (*pefile.Info, error)
	ReadFile(path string) ([]byte, error)
}

// Env décrit la machine sur laquelle on simule le chargement.
type Env struct {
	SystemRoot        string          `json:"system_root"`
	OSArch            string          `json:"os_arch"` // x64, arm64, x86
	KnownDLLs         map[string]bool `json:"known_dlls"`
	Path              []string        `json:"path"`
	SafeDllSearchMode bool            `json:"safe_dll_search_mode"`
	MaxDepth          int             `json:"max_depth"`
}

// Candidate est un emplacement où la DLL a été trouvée.
type Candidate struct {
	Path    string `json:"path"`
	Via     string `json:"via"`
	Version string `json:"version,omitempty"`
	Machine string `json:"machine,omitempty"`
	Skipped string `json:"skipped,omitempty"`
}

// Statuts d'une dépendance.
const (
	StatusOK       = "ok"
	StatusSystem   = "system" // DLL système (non parcourue récursivement)
	StatusAPISet   = "apiset" // api-ms-win-* : résolu par le schéma d'API sets
	StatusKnown    = "knowndll"
	StatusMissing  = "missing"
	StatusShadowed = "shadowed" // une version plus récente existe plus loin dans l'ordre de recherche
	StatusArch     = "arch-mismatch"
)

// Node est une dépendance résolue.
type Node struct {
	Name       string      `json:"name"`
	Resolved   string      `json:"resolved,omitempty"`
	Via        string      `json:"via,omitempty"`
	Status     string      `json:"status"`
	Version    string      `json:"version,omitempty"`
	Company    string      `json:"company,omitempty"`
	Machine    string      `json:"machine,omitempty"`
	DelayLoad  bool        `json:"delay_load,omitempty"`
	Note       string      `json:"note,omitempty"`
	Parent     string      `json:"parent,omitempty"`
	Depth      int         `json:"depth"`
	Candidates []Candidate `json:"candidates,omitempty"`
	Children   []*Node     `json:"children,omitempty"`
}

// Requirement est un runtime exigé par l'exécutable.
type Requirement struct {
	Kind    string `json:"kind"` // dotnet, dotnetfx, vcredist, sxs, java
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Arch    string `json:"arch,omitempty"`
	Source  string `json:"source"`
	Status  string `json:"status,omitempty"` // ok, missing, unknown (renseigné par Check)
	Found   string `json:"found,omitempty"`
}

// Result est l'analyse d'un exécutable.
type Result struct {
	Exe          string          `json:"exe"`
	Info         *pefile.Info    `json:"info"`
	Manifest     pefile.Manifest `json:"manifest"`
	Root         *Node           `json:"root"`
	Flat         []*Node         `json:"flat"`
	Requirements []Requirement   `json:"requirements,omitempty"`
	Warnings     []string        `json:"warnings,omitempty"`
	Env          Env             `json:"env"`
	Counts       map[string]int  `json:"counts"`
}

// Analyze analyse l'exécutable exe dans l'environnement env.
func Analyze(fs FS, env Env, exe string) (*Result, error) {
	info, err := fs.Image(exe)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", exe, err)
	}
	if env.MaxDepth <= 0 {
		env.MaxDepth = 12
	}
	r := &Result{Exe: exe, Info: info, Manifest: pefile.ParseManifest(info.Manifest), Env: env, Counts: map[string]int{}}
	appDir := winutil.DirWin(exe)
	sysDir := systemDir(env, info.Machine)
	root := &Node{Name: winutil.BaseWin(exe), Resolved: exe, Via: "exe", Status: StatusOK, Version: info.Version, Machine: info.Machine, Company: info.Strings["CompanyName"]}
	r.Root = root
	visited := map[string]*Node{strings.ToLower(root.Name): root}

	var walk func(parent *Node, img *pefile.Info, depth int)
	walk = func(parent *Node, img *pefile.Info, depth int) {
		deps := make([]struct {
			name  string
			delay bool
		}, 0, len(img.Imports)+len(img.DelayImports))
		for _, d := range img.Imports {
			deps = append(deps, struct {
				name  string
				delay bool
			}{d, false})
		}
		for _, d := range img.DelayImports {
			deps = append(deps, struct {
				name  string
				delay bool
			}{d, true})
		}
		for _, d := range deps {
			ln := strings.ToLower(d.name)
			if _, ok := visited[ln]; ok {
				continue // déjà chargée par le loader : même module, pas de nouvelle recherche
			}
			n := resolve(fs, env, d.name, appDir, sysDir, info.Machine)
			n.DelayLoad = d.delay
			n.Parent = parent.Name
			n.Depth = depth
			visited[ln] = n
			parent.Children = append(parent.Children, n)
			r.Flat = append(r.Flat, n)
			r.Counts[n.Status]++
			if (n.Status == StatusOK || n.Status == StatusShadowed) && depth < env.MaxDepth {
				if child, err := fs.Image(n.Resolved); err == nil {
					walk(n, child, depth+1)
				}
			}
		}
	}
	walk(root, info, 1)
	r.Requirements = requirements(fs, exe, info, r.Manifest, r.Flat)
	if info.IsDotNet {
		r.Warnings = append(r.Warnings, "exécutable .NET : les assemblies managées ne sont pas résolues, seules les dépendances natives le sont")
	}
	if len(info.DelayImports) > 0 {
		r.Warnings = append(r.Warnings, "certaines DLL sont en chargement différé (delay-load) : leur absence ne se manifeste qu'à l'usage de la fonction concernée")
	}
	return r, nil
}

func systemDir(env Env, machine string) string {
	if machine == "x86" && env.OSArch != "x86" {
		return env.SystemRoot + `\SysWOW64`
	}
	return env.SystemRoot + `\System32`
}

// compatible indique si une DLL de type dll peut être chargée par un processus de type exe.
func compatible(exe, dll string) bool {
	if exe == dll || dll == "" {
		return true
	}
	// ARM64EC / x64 sur ARM64 : un processus x64 émulé charge des DLL x64 ou arm64ec.
	if (exe == "x64" && dll == "arm64ec") || (exe == "arm64ec" && dll == "x64") {
		return true
	}
	return false
}

var apiSetRe = regexp.MustCompile(`(?i)^(api|ext)-ms-[a-z0-9-]+\.dll$`)

func resolve(fs FS, env Env, name, appDir, sysDir, exeMachine string) *Node {
	n := &Node{Name: name}
	if apiSetRe.MatchString(name) {
		n.Status, n.Via = StatusAPISet, "apiset"
		n.Note = "redirigé par le schéma d'API sets vers une DLL système"
		return n
	}
	ln := strings.ToLower(name)
	type loc struct{ dir, via string }
	var locs []loc
	if env.KnownDLLs[ln] {
		locs = append(locs, loc{sysDir, "knowndll"})
	}
	locs = append(locs, loc{appDir, "app-dir"})
	if !env.SafeDllSearchMode {
		// SafeDllSearchMode=0 : le dossier courant passe avant System32 ; simulé = dossier de l'application.
		locs = append(locs, loc{appDir, "cwd"})
	}
	locs = append(locs, loc{sysDir, "system32"}, loc{env.SystemRoot + `\System`, "system16"}, loc{env.SystemRoot, "windows"})
	for i, p := range env.Path {
		locs = append(locs, loc{p, fmt.Sprintf("path:%d", i+1)})
	}
	seen := map[string]bool{}
	for _, l := range locs {
		if l.dir == "" {
			continue
		}
		p := winutil.JoinWin(l.dir, name)
		np := winutil.NormPath(p)
		if seen[np] {
			continue
		}
		seen[np] = true
		if !fs.Exists(p) {
			continue
		}
		c := Candidate{Path: p, Via: l.via}
		if img, err := fs.Image(p); err == nil {
			c.Version, c.Machine = img.Version, img.Machine
			if n.Company == "" && n.Resolved == "" && compatible(exeMachine, img.Machine) {
				n.Company = img.Strings["CompanyName"]
			}
		}
		if !compatible(exeMachine, c.Machine) {
			c.Skipped = "architecture " + c.Machine
		}
		n.Candidates = append(n.Candidates, c)
		if n.Resolved == "" && c.Skipped == "" {
			n.Resolved, n.Via, n.Version, n.Machine = c.Path, c.Via, c.Version, c.Machine
		}
		if l.via == "knowndll" && n.Resolved != "" {
			break // KnownDLLs : jamais d'autre emplacement
		}
	}
	switch {
	case n.Resolved == "" && len(n.Candidates) > 0:
		n.Status = StatusArch
		n.Resolved = n.Candidates[0].Path
		n.Machine = n.Candidates[0].Machine
		n.Note = fmt.Sprintf("seule une version %s existe, le processus est %s (erreur 0xc000007b)", n.Candidates[0].Machine, exeMachine)
	case n.Resolved == "":
		n.Status = StatusMissing
		n.Note = "introuvable dans l'ordre de recherche (application, système, Windows, PATH)"
	case n.Via == "knowndll":
		n.Status = StatusKnown
	default:
		n.Status = StatusOK
		if strings.EqualFold(winutil.DirWin(n.Resolved), sysDir) || strings.EqualFold(winutil.DirWin(n.Resolved), env.SystemRoot) {
			n.Status = StatusSystem
		}
		for _, c := range n.Candidates {
			if c.Skipped == "" && c.Path != n.Resolved && c.Version != "" && n.Version != "" && vers.Compare(c.Version, n.Version) > 0 {
				n.Status = StatusShadowed
				n.Note = fmt.Sprintf("masque une version plus récente (%s) : %s", c.Version, c.Path)
				break
			}
		}
		if n.Status == StatusOK && strings.HasPrefix(n.Via, "path:") {
			n.Note = "résolue via le PATH : dépend de l'ordre des entrées"
		}
	}
	return n
}

var vcByDLL = map[string]string{
	"vcruntime140.dll": "2015-2022", "vcruntime140_1.dll": "2015-2022", "msvcp140.dll": "2015-2022", "msvcp140_1.dll": "2015-2022",
	"msvcp140_2.dll": "2015-2022", "concrt140.dll": "2015-2022", "vcomp140.dll": "2015-2022", "mfc140u.dll": "2015-2022", "mfc140.dll": "2015-2022",
	"msvcr120.dll": "2013", "msvcp120.dll": "2013", "mfc120u.dll": "2013", "msvcr110.dll": "2012", "msvcp110.dll": "2012",
	"msvcr100.dll": "2010", "msvcp100.dll": "2010", "mfc100u.dll": "2010", "msvcr90.dll": "2008", "msvcp90.dll": "2008",
	"msvcr80.dll": "2005", "msvcp80.dll": "2005", "msvbvm60.dll": "VB6",
}

func requirements(fs FS, exe string, info *pefile.Info, m pefile.Manifest, flat []*Node) []Requirement {
	var out []Requirement
	seen := map[string]bool{}
	add := func(r Requirement) {
		k := r.Kind + "|" + strings.ToLower(r.Name) + "|" + r.Version + "|" + r.Arch
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	for _, n := range flat {
		if fam, ok := vcByDLL[strings.ToLower(n.Name)]; ok {
			if fam == "VB6" {
				add(Requirement{Kind: "vb6", Name: "Runtime Visual Basic 6", Source: "import " + n.Name, Arch: "x86"})
				continue
			}
			add(Requirement{Kind: "vcredist", Name: "Visual C++ " + fam, Arch: info.Machine, Source: "import " + n.Name})
		}
	}
	for _, d := range m.Dependencies {
		l := strings.ToLower(d.Name)
		switch {
		case strings.HasPrefix(l, "microsoft.vc80."):
			add(Requirement{Kind: "vcredist", Name: "Visual C++ 2005", Version: d.Version, Arch: info.Machine, Source: "manifeste SxS " + d.Name})
		case strings.HasPrefix(l, "microsoft.vc90."):
			add(Requirement{Kind: "vcredist", Name: "Visual C++ 2008", Version: d.Version, Arch: info.Machine, Source: "manifeste SxS " + d.Name})
		case strings.HasPrefix(l, "microsoft.windows.common-controls"), strings.HasPrefix(l, "microsoft.windows.gdiplus"):
			// fourni par Windows
		default:
			add(Requirement{Kind: "sxs", Name: d.Name, Version: d.Version, Arch: d.Arch, Source: "manifeste SxS"})
		}
	}
	base := exe
	if i := strings.LastIndexByte(exe, '.'); i > strings.LastIndexAny(exe, `\/`) {
		base = exe[:i]
	}
	if b, err := fs.ReadFile(base + ".runtimeconfig.json"); err == nil {
		var rc struct {
			RuntimeOptions struct {
				TFM         string                           `json:"tfm"`
				RollForward string                           `json:"rollForward"`
				Framework   *struct{ Name, Version string }  `json:"framework"`
				Frameworks  []struct{ Name, Version string } `json:"frameworks"`
			} `json:"runtimeOptions"`
		}
		if json.Unmarshal(b, &rc) == nil {
			fws := rc.RuntimeOptions.Frameworks
			if rc.RuntimeOptions.Framework != nil {
				fws = append(fws, *rc.RuntimeOptions.Framework)
			}
			for _, f := range fws {
				src := "runtimeconfig.json"
				if rc.RuntimeOptions.RollForward != "" {
					src += " (rollForward=" + rc.RuntimeOptions.RollForward + ")"
				}
				add(Requirement{Kind: "dotnet", Name: f.Name, Version: f.Version, Arch: info.Machine, Source: src})
			}
		}
	} else if info.IsDotNet {
		ver := "4.x"
		if b, err := fs.ReadFile(exe + ".config"); err == nil {
			if mm := regexp.MustCompile(`(?i)<supportedRuntime[^>]*sku="\.NETFramework,Version=v([0-9.]+)`).FindSubmatch(b); mm != nil {
				ver = string(mm[1])
			} else if mm := regexp.MustCompile(`(?i)<supportedRuntime[^>]*version="v([0-9.]+)`).FindSubmatch(b); mm != nil {
				ver = string(mm[1])
			}
		}
		add(Requirement{Kind: "dotnetfx", Name: ".NET Framework", Version: ver, Source: "en-tête CLR / .config"})
	}
	dir := winutil.DirWin(exe)
	for _, p := range []string{base + ".l4j.ini", winutil.JoinWin(dir, "jre", "bin", "java.exe"), winutil.JoinWin(dir, "runtime", "bin", "java.exe")} {
		if fs.Exists(p) {
			src := "lanceur Java (" + winutil.BaseWin(p) + ")"
			if strings.HasSuffix(strings.ToLower(p), "java.exe") {
				add(Requirement{Kind: "java", Name: "JRE embarqué", Source: src, Status: "ok", Found: p})
			} else {
				add(Requirement{Kind: "java", Name: "Java", Source: src})
			}
		}
	}
	return out
}

// Check confronte les exigences aux runtimes d'un relevé.
func Check(reqs []Requirement, s *snapshot.Snapshot) []Requirement {
	out := make([]Requirement, len(reqs))
	copy(out, reqs)
	for i := range out {
		r := &out[i]
		if r.Status != "" {
			continue
		}
		r.Status = "unknown"
		for _, e := range s.Entities {
			if e.Category != snapshot.CatRuntime {
				continue
			}
			switch r.Kind {
			case "vcredist":
				if e.Kind == "vcredist" && e.Name == r.Name && (r.Arch == "" || e.Arch == r.Arch) {
					r.Status, r.Found = "ok", e.Version
				}
			case "dotnet":
				if e.Kind == "dotnet" && strings.EqualFold(e.Name, r.Name) && vers.Major(e.Version) == vers.Major(r.Version) && vers.Compare(e.Version, r.Version) >= 0 {
					if r.Arch == "" || e.Arch == r.Arch || (r.Arch == "x64" && e.Arch == "x64") {
						r.Status, r.Found = "ok", e.Version
					}
				}
			case "dotnetfx":
				if e.Kind == "dotnetfx" && vers.Major(e.Version) == vers.Major(r.Version) && (r.Version == "4.x" || vers.Compare(e.Version, r.Version) >= 0) {
					r.Status, r.Found = "ok", e.Version
				}
			case "java":
				if e.Kind == "java" {
					r.Status, r.Found = "ok", e.Name+" "+e.Version
				}
			}
			if r.Status == "ok" {
				break
			}
		}
		if r.Status == "unknown" && r.Kind != "sxs" && r.Kind != "vb6" {
			r.Status = "missing"
		}
	}
	return out
}

// Entities convertit une analyse en entités de relevé (catégorie focus), pour le diff.
func Entities(r *Result, profile string) []snapshot.Entity {
	exeBase := strings.ToLower(winutil.BaseWin(r.Exe))
	norm := func(p string) string {
		if profile != "" {
			if i := strings.Index(strings.ToLower(p), strings.ToLower(profile)); i >= 0 {
				return p[:i] + "%USERPROFILE%" + p[i+len(profile):]
			}
		}
		return p
	}
	out := []snapshot.Entity{{
		Key: snapshot.MakeKey(snapshot.CatFocus, exeBase, "exe"), Category: snapshot.CatFocus, Kind: "exe",
		Name: winutil.BaseWin(r.Exe), Version: r.Info.Version, Arch: r.Info.Machine, Publisher: r.Info.Strings["CompanyName"],
		Attrs: clean(map[string]string{"exe": norm(r.Exe), "subsystem": r.Info.Subsystem, "dotnet": boolStr(r.Info.IsDotNet),
			"execution_level": r.Manifest.ExecutionLevel, "active_code_page": r.Manifest.ActiveCodePage,
			"missing": fmt.Sprint(r.Counts[StatusMissing]), "shadowed": fmt.Sprint(r.Counts[StatusShadowed]), "arch_mismatch": fmt.Sprint(r.Counts[StatusArch])}),
	}}
	for _, n := range r.Flat {
		var cands []string
		for _, c := range n.Candidates {
			s := norm(c.Path)
			if c.Version != "" {
				s += " (" + c.Version + ")"
			}
			if c.Skipped != "" {
				s += " [ignoré : " + c.Skipped + "]"
			}
			cands = append(cands, s)
		}
		out = append(out, snapshot.Entity{
			Key: snapshot.MakeKey(snapshot.CatFocus, exeBase, strings.ToLower(n.Name)), Category: snapshot.CatFocus, Kind: "dll",
			Name: strings.ToLower(n.Name), Version: n.Version, Arch: n.Machine, Publisher: n.Company,
			Attrs: clean(map[string]string{"exe": norm(r.Exe), "resolved": norm(n.Resolved), "via": n.Via, "status": n.Status,
				"note": norm(n.Note), "delay_load": boolStr(n.DelayLoad), "parent": n.Parent, "depth": fmt.Sprint(n.Depth),
				"candidates": strings.Join(cands, " ; ")}),
		})
	}
	for _, q := range r.Requirements {
		out = append(out, snapshot.Entity{
			Key: snapshot.MakeKey(snapshot.CatFocus, exeBase, "req", q.Kind, q.Name), Category: snapshot.CatFocus, Kind: "requirement",
			Name: q.Name, Version: q.Version, Arch: q.Arch,
			Attrs: clean(map[string]string{"exe": norm(r.Exe), "requirement": q.Kind, "source": q.Source, "found": q.Found}),
		})
	}
	return out
}

func clean(m map[string]string) map[string]string {
	for k, v := range m {
		if v == "" || v == "false" || (v == "0" && (k == "missing" || k == "shadowed" || k == "arch_mismatch")) {
			delete(m, k)
		}
	}
	return m
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// SortedFlat renvoie les dépendances triées : problèmes d'abord.
func (r *Result) SortedFlat() []*Node {
	out := append([]*Node{}, r.Flat...)
	rank := map[string]int{StatusMissing: 0, StatusArch: 1, StatusShadowed: 2, StatusOK: 3, StatusSystem: 4, StatusKnown: 5, StatusAPISet: 6}
	sort.SliceStable(out, func(i, j int) bool {
		if rank[out[i].Status] != rank[out[j].Status] {
			return rank[out[i].Status] < rank[out[j].Status]
		}
		return out[i].Depth < out[j].Depth
	})
	return out
}

// OSFS est le système de fichiers réel.
type OSFS struct{}

func (OSFS) Exists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
func (OSFS) Image(p string) (*pefile.Info, error) { return pefile.Open(p) }
func (OSFS) ReadFile(p string) ([]byte, error)    { return os.ReadFile(p) }
