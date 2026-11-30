// Package diff compare deux relevés : chaque écart est classé ajouté, retiré
// ou modifié, filtré du bruit (dates d'installation, GUID de cache, variables
// volatiles…) et noté pour faire remonter en premier ce qui casse une application.
package diff

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vers"
)

// Types d'écart.
const (
	Added    = "added"    // présent sur B seulement
	Removed  = "removed"  // présent sur A seulement
	Modified = "modified" // présent des deux côtés, différent
	Same     = "same"
)

// FieldDiff est un champ qui diffère.
type FieldDiff struct {
	Field string `json:"field"`
	A     string `json:"a"`
	B     string `json:"b"`
}

// Change est un écart entre A et B.
type Change struct {
	Type     string           `json:"type"`
	Category string           `json:"category"`
	Kind     string           `json:"kind"`
	Key      string           `json:"key"`
	Name     string           `json:"name"`
	A        *snapshot.Entity `json:"a,omitempty"`
	B        *snapshot.Entity `json:"b,omitempty"`
	Fields   []FieldDiff      `json:"fields,omitempty"`
	Score    int              `json:"score"`
	Reason   string           `json:"reason,omitempty"`
}

// Side résume un relevé comparé.
type Side struct {
	Name      string        `json:"name"`
	Host      snapshot.Host `json:"host"`
	CreatedAt time.Time     `json:"created_at"`
	Entities  int           `json:"entities"`
	Degraded  bool          `json:"degraded"`
}

// Stats compte les écarts d'une catégorie.
type Stats struct {
	Added    int `json:"added"`
	Removed  int `json:"removed"`
	Modified int `json:"modified"`
	Same     int `json:"same"`
}

// Result est le résultat d'une comparaison.
type Result struct {
	A        Side             `json:"a"`
	B        Side             `json:"b"`
	Changes  []Change         `json:"changes"`
	Stats    map[string]Stats `json:"stats"`
	Ignored  int              `json:"ignored"`
	Warnings []string         `json:"warnings,omitempty"`
}

// Options règle la comparaison.
type Options struct {
	IncludeSame bool     // inclure les entités identiques
	KeepNoise   bool     // désactiver le filtre anti-bruit
	Categories  []string // restreindre (vide = toutes)
	IgnoreAttrs []string // attributs supplémentaires à ignorer
}

// NoiseAttrs sont ignorés par défaut : ils diffèrent d'un poste à l'autre sans effet fonctionnel.
var NoiseAttrs = map[string]bool{
	"install_date": true, "msi_install_date": true, "estimated_size_kb": true, "uninstall_key": true,
	"msi_local_package": true, "msi_package_name": true, "local_package": true, "pid": true, "volatile_pid": true,
	"position": true, "grace_minutes": true, "instances": true, "product_id": true, "sku_id": true,
	"source": true, "scope": false, "friendly_name": true, "hardware_id": true, "description": false,
	"kms_port": false, "path_rank": false,
}

// Compare compare A (référence) et B.
func Compare(a, b *snapshot.Snapshot, opts Options) *Result {
	res := &Result{
		A:     side(a),
		B:     side(b),
		Stats: map[string]Stats{},
	}
	if a.Degraded != b.Degraded {
		res.Warnings = append(res.Warnings, "un seul des deux relevés a été fait en administrateur : certains écarts peuvent venir des droits")
	}
	if a.Host.OSInstallType != "" && b.Host.OSInstallType != "" && a.Host.OSInstallType != b.Host.OSInstallType {
		res.Warnings = append(res.Warnings, "comparaison poste client / serveur : attendez-vous à de nombreux écarts système")
	}
	ignore := map[string]bool{}
	for k, v := range NoiseAttrs {
		if v {
			ignore[k] = true
		}
	}
	for _, k := range opts.IgnoreAttrs {
		ignore[k] = true
	}
	catOK := func(c string) bool {
		if len(opts.Categories) == 0 {
			return true
		}
		for _, x := range opts.Categories {
			if x == c {
				return true
			}
		}
		return false
	}
	keep := func(e snapshot.Entity) bool {
		if !catOK(e.Category) {
			return false
		}
		if !opts.KeepNoise && e.Attr("volatile") == "true" {
			res.Ignored++
			return false
		}
		return true
	}
	ia, ib := map[string]snapshot.Entity{}, map[string]snapshot.Entity{}
	for _, e := range a.Entities {
		if keep(e) {
			ia[e.Key] = e
		}
	}
	for _, e := range b.Entities {
		if keep(e) {
			ib[e.Key] = e
		}
	}

	var onlyA, onlyB []snapshot.Entity
	for k, ea := range ia {
		eb, ok := ib[k]
		if !ok {
			onlyA = append(onlyA, ea)
			continue
		}
		res.add(compareEntities(ea, eb, ignore, opts), opts)
	}
	for k, eb := range ib {
		if _, ok := ia[k]; !ok {
			onlyB = append(onlyB, eb)
		}
	}

	// Rapprochement des entités dont seule la version (dans la clé) change.
	groupsA, groupsB := map[string][]snapshot.Entity{}, map[string][]snapshot.Entity{}
	for _, e := range onlyA {
		groupsA[PairKey(e)] = append(groupsA[PairKey(e)], e)
	}
	for _, e := range onlyB {
		groupsB[PairKey(e)] = append(groupsB[PairKey(e)], e)
	}
	for g, la := range groupsA {
		lb := groupsB[g]
		if len(lb) > 0 && len(la) == len(lb) {
			sortByVersion(la)
			sortByVersion(lb)
			for i := range la {
				c := compareEntities(la[i], lb[i], ignore, opts)
				res.add(c, opts)
			}
			delete(groupsB, g)
			continue
		}
		for _, e := range la {
			e := e
			res.add(Change{Type: Removed, Category: e.Category, Kind: e.Kind, Key: e.Key, Name: e.Name, A: &e}, opts)
		}
	}
	for _, lb := range groupsB {
		for _, e := range lb {
			e := e
			res.add(Change{Type: Added, Category: e.Category, Kind: e.Kind, Key: e.Key, Name: e.Name, B: &e}, opts)
		}
	}
	for i := range res.Changes {
		res.Changes[i].Score, res.Changes[i].Reason = Score(res.Changes[i])
	}
	sort.SliceStable(res.Changes, func(i, j int) bool {
		ci, cj := res.Changes[i], res.Changes[j]
		if ci.Score != cj.Score {
			return ci.Score > cj.Score
		}
		if ci.Category != cj.Category {
			return catOrder(ci.Category) < catOrder(cj.Category)
		}
		return strings.ToLower(ci.Name) < strings.ToLower(cj.Name)
	})
	return res
}

func (r *Result) add(c Change, opts Options) {
	s := r.Stats[c.Category]
	switch c.Type {
	case Added:
		s.Added++
	case Removed:
		s.Removed++
	case Modified:
		s.Modified++
	case Same:
		s.Same++
	}
	r.Stats[c.Category] = s
	if c.Type == Same && !opts.IncludeSame {
		return
	}
	r.Changes = append(r.Changes, c)
}

func side(s *snapshot.Snapshot) Side {
	return Side{Name: s.Name(), Host: s.Host, CreatedAt: s.CreatedAt, Entities: len(s.Entities), Degraded: s.Degraded}
}

func compareEntities(a, b snapshot.Entity, ignore map[string]bool, opts Options) Change {
	c := Change{Category: a.Category, Kind: a.Kind, Key: a.Key, Name: a.Name, A: &a, B: &b}
	if a.Key != b.Key {
		c.Key = a.Key + " → " + b.Key
	}
	cmp := func(field, x, y string) {
		if normValue(x) != normValue(y) {
			c.Fields = append(c.Fields, FieldDiff{Field: field, A: x, B: y})
		}
	}
	cmp("name", a.Name, b.Name)
	cmp("version", a.Version, b.Version)
	cmp("publisher", a.Publisher, b.Publisher)
	cmp("arch", a.Arch, b.Arch)
	keys := map[string]bool{}
	for k := range a.Attrs {
		keys[k] = true
	}
	for k := range b.Attrs {
		keys[k] = true
	}
	var sorted []string
	for k := range keys {
		if !opts.KeepNoise && ignore[k] {
			continue
		}
		sorted = append(sorted, k)
	}
	sort.Strings(sorted)
	for _, k := range sorted {
		cmp(k, a.Attr(k), b.Attr(k))
	}
	if len(c.Fields) == 0 {
		c.Type = Same
	} else {
		c.Type = Modified
	}
	return c
}

// normValue neutralise la casse et les différences de séparateur de chemin.
func normValue(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, "/", `\`)))
}

var (
	versionToken = regexp.MustCompile(`\b[vV]?\d+([._]\d+)+[a-z]?\b|\(\s*\d+[^)]*\)|\b\d{2,}\b`)
	spaces       = regexp.MustCompile(`\s+`)
)

// PairKey renvoie la clé de rapprochement d'une entité : catégorie, type, nom sans
// numéros de version, architecture.
func PairKey(e snapshot.Entity) string {
	name := versionToken.ReplaceAllString(strings.ToLower(e.Name), " ")
	name = spaces.ReplaceAllString(strings.TrimSpace(name), " ")
	return strings.ToLower(e.Category + "|" + e.Kind + "|" + name + "|" + e.Arch + "|" + e.Publisher)
}

func sortByVersion(l []snapshot.Entity) {
	sort.SliceStable(l, func(i, j int) bool { return vers.Compare(l[i].Version, l[j].Version) < 0 })
}

func catOrder(c string) int {
	for i, x := range snapshot.Categories {
		if x == c {
			return i
		}
	}
	return len(snapshot.Categories)
}

// Score attribue une pertinence (0-100) : runtimes, DLL et accès aux données d'abord.
func Score(c Change) (int, string) {
	e := c.A
	if e == nil {
		e = c.B
	}
	score, reason := 30, ""
	switch c.Category {
	case snapshot.CatFocus:
		score, reason = 100, "dépendance de l'exécutable analysé"
	case snapshot.CatRuntime:
		switch c.Kind {
		case "odbc-driver", "odbc-dsn", "oledb", "sqlclient", "access-engine":
			score, reason = 95, "accès aux données (ODBC / OLE DB)"
		case "path-winner":
			score, reason = 92, "exécutable résolu par le PATH"
		default:
			score, reason = 90, "runtime"
		}
	case snapshot.CatDLL:
		score, reason = 85, "DLL système clé"
		if c.Kind == "appinit" || c.Kind == "appcertdll" {
			score, reason = 90, "injection de DLL (AppInit/AppCert)"
		}
		if c.Kind == "knowndll" {
			score = 80
		}
	case snapshot.CatEnv:
		switch c.Kind {
		case "codepage", "regional", "tls", "tls-dotnet", "proxy", "dllsearch", "path-effective":
			score, reason = 80, "piège classique d'ERP (régional, TLS, proxy, PATH)"
		case "path":
			score, reason = 70, "entrée du PATH"
		case "hosts", "hosts-file":
			score, reason = 65, "fichier hosts"
		case "timezone":
			score, reason = 60, "fuseau horaire"
		case "uac", "dep", "filesystem":
			score, reason = 55, "sécurité système"
		case "var":
			score, reason = 50, "variable d'environnement"
		case "mapped-drive", "drive":
			score, reason = 45, "lecteur réseau"
		case "font":
			score, reason = 25, "police"
		}
	case snapshot.CatDriver:
		score, reason = 55, "pilote"
	case snapshot.CatCert:
		score, reason = 45, "certificat"
		if e != nil && e.Attr("root_origin") == "added" {
			score, reason = 60, "racine ajoutée hors programme Microsoft"
		}
	case snapshot.CatLicense:
		score, reason = 35, "licence"
	case snapshot.CatSoftware:
		score, reason = 40, "logiciel"
		if e != nil {
			switch {
			case e.Kind == "appx" && e.Attr("system") == "true":
				score = 10
			case e.Attr("hidden") == "true":
				score = 20
			case e.Kind == "portable":
				score = 30
			}
		}
	case snapshot.CatService:
		score, reason = 30, "service"
		if c.Kind == "kernel-driver" || c.Kind == "fs-driver" {
			score, reason = 45, "pilote noyau"
		}
		if c.Type == Modified && onlyFields(c, "state", "version") {
			score, reason = 15, "état du service"
		}
	case snapshot.CatFirewall:
		score, reason = 20, "règle de pare-feu"
		if c.Kind == "profile" {
			score, reason = 50, "profil de pare-feu"
		}
	}
	switch c.Type {
	case Removed:
		score += 8 // absent du poste comparé : cause fréquente de panne
	case Modified:
		if hasField(c, "version") {
			score += 4
		}
	case Same:
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return score, reason
}

func hasField(c Change, f string) bool {
	for _, x := range c.Fields {
		if x.Field == f {
			return true
		}
	}
	return false
}

func onlyFields(c Change, fs ...string) bool {
	for _, x := range c.Fields {
		ok := false
		for _, f := range fs {
			if x.Field == f {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

// Filter renvoie les écarts correspondant à une recherche texte et des types.
func (r *Result) Filter(query string, types ...string) []Change {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []Change
	for _, c := range r.Changes {
		if len(types) > 0 {
			ok := false
			for _, t := range types {
				if t == c.Type {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		if q != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Key), q) {
			continue
		}
		out = append(out, c)
	}
	return out
}
