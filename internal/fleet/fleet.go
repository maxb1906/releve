// Package fleet construit la vue parc : matrice logiciel × machine, versions
// divergentes et certificats qui expirent sur l'ensemble des postes.
package fleet

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/diff"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vers"
)

// Machine résume un poste du parc.
type Machine struct {
	Name      string         `json:"name"`
	OS        string         `json:"os"`
	Arch      string         `json:"arch"`
	CreatedAt time.Time      `json:"created_at"`
	File      string         `json:"file,omitempty"`
	Entities  int            `json:"entities"`
	Alerts    map[string]int `json:"alerts"`
	Degraded  bool           `json:"degraded"`
}

// Row est une ligne de la matrice.
type Row struct {
	ID        string   `json:"id"`
	Category  string   `json:"category"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Publisher string   `json:"publisher,omitempty"`
	Arch      string   `json:"arch,omitempty"`
	Versions  []string `json:"versions"` // une case par machine, "" = absent
	Present   int      `json:"present"`
	Divergent bool     `json:"divergent"`
	Latest    string   `json:"latest,omitempty"`
}

// CertExpiry est un certificat proche de l'expiration sur un poste.
type CertExpiry struct {
	Machine    string `json:"machine"`
	Name       string `json:"name"`
	Store      string `json:"store"`
	NotAfter   string `json:"not_after"`
	DaysLeft   int    `json:"days_left"`
	Thumbprint string `json:"thumbprint"`
}

// Fleet est la vue parc.
type Fleet struct {
	Machines []Machine    `json:"machines"`
	Rows     []Row        `json:"rows"`
	Certs    []CertExpiry `json:"certs"`
	Warnings []string     `json:"warnings,omitempty"`
}

// DefaultCategories sont les catégories affichées dans la matrice.
var DefaultCategories = []string{snapshot.CatSoftware, snapshot.CatRuntime}

// Build construit la vue parc.
func Build(snaps []*snapshot.Snapshot, categories []string, certDays int, now time.Time) *Fleet {
	if len(categories) == 0 {
		categories = DefaultCategories
	}
	if certDays <= 0 {
		certDays = 90
	}
	catOK := map[string]bool{}
	for _, c := range categories {
		catOK[c] = true
	}
	f := &Fleet{}
	rows := map[string]*Row{}
	for i, s := range snaps {
		f.Machines = append(f.Machines, Machine{
			Name: s.Name(), OS: strings.TrimSpace(s.Host.OSName + " " + s.Host.OSDisplayVersion), Arch: s.Host.Arch,
			CreatedAt: s.CreatedAt, Entities: len(s.Entities), Degraded: s.Degraded,
			Alerts: alerts.Count(alerts.Compute(s, alerts.DefaultThresholds, now)),
		})
		for _, e := range s.Entities {
			if e.Category == snapshot.CatCert {
				if na, err := time.Parse(time.RFC3339, e.Attr("not_after")); err == nil {
					days := int(na.Sub(now).Hours() / 24)
					st := strings.ToLower(e.Attr("store"))
					if days < certDays && st != "root" && st != "authroot" && st != "disallowed" && st != "ca" {
						f.Certs = append(f.Certs, CertExpiry{Machine: s.Name(), Name: e.Name, Store: e.Attr("location") + `\` + e.Attr("store"),
							NotAfter: na.Format("2006-01-02"), DaysLeft: days, Thumbprint: e.Attr("thumbprint")})
					}
				}
			}
			if !catOK[e.Category] || e.Attr("system") == "true" || e.Attr("hidden") == "true" {
				continue
			}
			id := diff.PairKey(e)
			r, ok := rows[id]
			if !ok {
				r = &Row{ID: id, Category: e.Category, Kind: e.Kind, Name: e.Name, Publisher: e.Publisher, Arch: e.Arch, Versions: make([]string, len(snaps))}
				rows[id] = r
			}
			v := e.Version
			if v == "" {
				v = "✓"
			}
			if r.Versions[i] == "" {
				r.Versions[i] = v
			} else if !strings.Contains(r.Versions[i], v) {
				r.Versions[i] += ", " + v
			}
		}
	}
	for _, r := range rows {
		distinct := map[string]bool{}
		for _, v := range r.Versions {
			if v != "" {
				r.Present++
				distinct[v] = true
				for _, p := range strings.Split(v, ", ") {
					if vers.Compare(p, r.Latest) > 0 {
						r.Latest = p
					}
				}
			}
		}
		r.Divergent = len(distinct) > 1 || (r.Present > 0 && r.Present < len(snaps))
		f.Rows = append(f.Rows, *r)
	}
	sort.Slice(f.Rows, func(i, j int) bool {
		if f.Rows[i].Category != f.Rows[j].Category {
			return f.Rows[i].Category > f.Rows[j].Category // runtimes avant logiciels
		}
		return strings.ToLower(f.Rows[i].Name) < strings.ToLower(f.Rows[j].Name)
	})
	sort.Slice(f.Certs, func(i, j int) bool { return f.Certs[i].DaysLeft < f.Certs[j].DaysLeft })
	return f
}

// LoadDir lit tous les relevés d'un dossier (les fichiers chiffrés exigent password).
func LoadDir(dir, password string) ([]*snapshot.Snapshot, []string, []string) {
	var snaps []*snapshot.Snapshot
	var files, warns []string
	seen := map[string]string{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, []string{err.Error()}
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext != snapshot.Extension && ext != ".json" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		s, err := snapshot.ReadFile(p, password)
		if err != nil {
			warns = append(warns, fmt.Sprintf("%s : %v", e.Name(), err))
			continue
		}
		id := s.Name() + "|" + s.CreatedAt.String()
		if prev, dup := seen[id]; dup {
			warns = append(warns, fmt.Sprintf("%s : même relevé que %s, ignoré", e.Name(), filepath.Base(prev)))
			continue
		}
		seen[id] = p
		snaps = append(snaps, s)
		files = append(files, p)
	}
	return snaps, files, warns
}
