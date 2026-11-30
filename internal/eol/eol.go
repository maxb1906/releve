// Package eol embarque la table des fins de vie (générée au build depuis endoflife.date)
// et l'interroge sans aucun accès réseau.
package eol

//go:generate go run ../../tools/eolgen -o data.json

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/maxb1906/releve/internal/vers"
)

//go:embed data.json
var raw []byte

// Release est un cycle de vie produit.
type Release struct {
	Cycle  string `json:"cycle"`
	EOL    string `json:"eol,omitempty"`
	IsEOL  bool   `json:"is_eol"`
	LTS    bool   `json:"lts,omitempty"`
	Latest string `json:"latest,omitempty"`
	Label  string `json:"label,omitempty"`
}

type table struct {
	GeneratedAt string               `json:"generated_at"`
	Source      string               `json:"source"`
	Products    map[string][]Release `json:"products"`
}

var (
	once sync.Once
	tbl  table
)

func load() {
	once.Do(func() { _ = json.Unmarshal(raw, &tbl) })
}

// GeneratedAt renvoie la date de génération de la table.
func GeneratedAt() string { load(); return tbl.GeneratedAt }

// Lookup cherche le cycle correspondant à une version : le nom de cycle le plus long
// qui préfixe la version sur une frontière de segment.
func Lookup(product, version string) (Release, bool) {
	load()
	rels := tbl.Products[product]
	v := strings.ToLower(strings.TrimSpace(version))
	if strings.HasSuffix(product, "jdk") || product == "eclipse-temurin" || product == "amazon-corretto" || product == "azul-zulu" {
		if m := vers.JavaMajor(v); m > 0 {
			v = itoa(m)
		}
	}
	var best Release
	found := false
	for _, r := range rels {
		c := strings.ToLower(r.Cycle)
		if v == c || strings.HasPrefix(v, c+".") || strings.HasPrefix(v, c+"-") || strings.HasPrefix(v, c+"_") {
			if !found || len(c) > len(best.Cycle) {
				best, found = r, true
			}
		}
	}
	return best, found
}

// Status décrit l'état d'un cycle à une date donnée.
type Status struct {
	Product  string `json:"product"`
	Cycle    string `json:"cycle"`
	EOL      string `json:"eol,omitempty"`
	Expired  bool   `json:"expired"`
	DaysLeft int    `json:"days_left"`
	Latest   string `json:"latest,omitempty"`
}

// Check renvoie l'état de fin de vie pour une version, à la date now.
func Check(product, version string, now time.Time) (Status, bool) {
	r, ok := Lookup(product, version)
	if !ok {
		return Status{}, false
	}
	s := Status{Product: product, Cycle: r.Cycle, EOL: r.EOL, Latest: r.Latest, DaysLeft: 1 << 30}
	if r.EOL != "" {
		if t, err := time.Parse("2006-01-02", r.EOL); err == nil {
			s.DaysLeft = int(t.Sub(now).Hours() / 24)
			s.Expired = !now.Before(t)
		}
	} else if r.IsEOL {
		s.Expired = true
		s.DaysLeft = 0
	}
	return s, true
}

// JavaProduct associe un éditeur Java à un produit endoflife.date.
func JavaProduct(vendor string) string {
	switch vendor {
	case "Eclipse Temurin":
		return "eclipse-temurin"
	case "Oracle":
		return "oracle-jdk"
	case "Amazon Corretto":
		return "amazon-corretto"
	case "Azul Zulu":
		return "azul-zulu"
	case "Microsoft":
		return "microsoft-build-of-openjdk"
	}
	return ""
}

// WindowsCycle construit le cycle endoflife.date d'un Windows client/serveur.
func WindowsCycle(osName, displayVersion, edition, installType string) (product, cycle string) {
	n := strings.ToLower(osName)
	if installType == "Server" || strings.Contains(n, "server") {
		for _, y := range []string{"2025", "2022", "2019", "2016", "2012 r2", "2012"} {
			if strings.Contains(n, y) {
				return "windows-server", strings.ReplaceAll(y, " ", "-")
			}
		}
		return "", ""
	}
	major := ""
	switch {
	case strings.Contains(n, "windows 11"):
		major = "11"
	case strings.Contains(n, "windows 10"):
		major = "10"
	default:
		return "", ""
	}
	suffix := "-w"
	e := strings.ToLower(edition)
	if strings.Contains(e, "enterprise") || strings.Contains(e, "education") {
		suffix = "-e"
	}
	if strings.Contains(e, "ltsc") || strings.Contains(e, "enterprises") {
		return "windows", major + "-" + strings.ToLower(displayVersion) + "-e-lts"
	}
	return "windows", major + "-" + strings.ToLower(displayVersion) + suffix
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
