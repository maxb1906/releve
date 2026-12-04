// Package vuln embarque une base réduite de vulnérabilités activement
// exploitées (catalogue KEV de la CISA, plages de versions de la NVD) pour
// les logiciels à fort risque, générée au build : aucun accès réseau à
// l'exécution.
//
// TODO socle : base commune avec Arpent (internal/cve) — voir
// docs/DEMANDES_SOCLE.md (socle/vulndb).
package vuln

//go:generate go run ../../tools/vulngen -o data.json

import (
	_ "embed"
	"encoding/json"
	"sort"
	"sync"

	"github.com/maxb1906/releve/internal/vers"
)

//go:embed data.json
var raw []byte

// Range est une plage de versions vulnérables d'un produit CPE.
type Range struct {
	CPE            string `json:"cpe"`
	Version        string `json:"version,omitempty"` // version exacte
	StartIncluding string `json:"start_including,omitempty"`
	StartExcluding string `json:"start_excluding,omitempty"`
	EndIncluding   string `json:"end_including,omitempty"`
	EndExcluding   string `json:"end_excluding,omitempty"`
}

// Entry est une vulnérabilité.
type Entry struct {
	CVE      string  `json:"cve"`
	Name     string  `json:"name,omitempty"`
	CVSS     float64 `json:"cvss,omitempty"`
	KEVAdded string  `json:"kev_added,omitempty"`
	Ranges   []Range `json:"ranges"`
}

type db struct {
	GeneratedAt string  `json:"generated_at"`
	Source      string  `json:"source"`
	Entries     []Entry `json:"entries"`
}

var (
	once sync.Once
	base db
)

func load() { once.Do(func() { _ = json.Unmarshal(raw, &base) }) }

// GeneratedAt renvoie la date de la base.
func GeneratedAt() string { load(); return base.GeneratedAt }

// Size renvoie le nombre de vulnérabilités de la base.
func Size() int { load(); return len(base.Entries) }

// In reports whether version v is in the range.
func (r Range) In(v string) bool {
	if r.Version != "" {
		return vers.Compare(v, r.Version) == 0
	}
	if r.StartIncluding == "" && r.StartExcluding == "" && r.EndIncluding == "" && r.EndExcluding == "" {
		return false // « toutes versions » : trop vague pour conclure
	}
	switch {
	case r.StartIncluding != "" && vers.Compare(v, r.StartIncluding) < 0,
		r.StartExcluding != "" && vers.Compare(v, r.StartExcluding) <= 0,
		r.EndIncluding != "" && vers.Compare(v, r.EndIncluding) > 0,
		r.EndExcluding != "" && vers.Compare(v, r.EndExcluding) >= 0:
		return false
	}
	return true
}

// Match renvoie les vulnérabilités qui touchent un logiciel (nom affiché,
// version), triées par identifiant décroissant (les plus récentes d'abord).
func Match(name, version string) []Entry {
	if version == "" {
		return nil
	}
	cpes := CPEs(name)
	if len(cpes) == 0 {
		return nil
	}
	load()
	return match(base.Entries, cpes, version)
}

func match(entries []Entry, cpes []string, version string) []Entry {
	want := map[string]bool{}
	for _, c := range cpes {
		want[c] = true
	}
	var out []Entry
	for _, e := range entries {
		for _, r := range e.Ranges {
			if want[r.CPE] && r.In(version) {
				out = append(out, e)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CVE > out[j].CVE })
	return out
}
