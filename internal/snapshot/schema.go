// Package snapshot définit le schéma versionné d'un relevé et sa (dé)sérialisation.
//
// Un relevé est un instantané JSON normalisé : une liste d'entités à clé stable,
// des avertissements de collecte et des métadonnées sur la machine. Sur disque,
// il est compressé en zstd (extension .releve) et éventuellement chiffré.
package snapshot

import (
	"sort"
	"strings"
	"time"
)

// SchemaVersion est la version courante du schéma. Toute évolution incompatible
// l'incrémente ; Read refuse un schéma plus récent que celui qu'il connaît.
const SchemaVersion = 1

// Catégories d'entités.
const (
	CatSoftware = "software"
	CatRuntime  = "runtime"
	CatCert     = "cert"
	CatLicense  = "license"
	CatEnv      = "env"
	CatDLL      = "dll"
	CatDriver   = "driver"
	CatFirewall = "firewall"
	CatService  = "service"
	CatFocus    = "focus"
)

// Categories liste les catégories dans l'ordre d'affichage.
var Categories = []string{CatSoftware, CatRuntime, CatCert, CatLicense, CatEnv, CatDLL, CatDriver, CatFirewall, CatService, CatFocus}

// CategoryLabel donne le libellé français d'une catégorie.
func CategoryLabel(c string) string {
	switch c {
	case CatSoftware:
		return "Logiciels"
	case CatRuntime:
		return "Runtimes"
	case CatCert:
		return "Certificats"
	case CatLicense:
		return "Licences"
	case CatEnv:
		return "Environnement"
	case CatDLL:
		return "DLL"
	case CatDriver:
		return "Pilotes"
	case CatFirewall:
		return "Pare-feu"
	case CatService:
		return "Services"
	case CatFocus:
		return "Focus exe"
	}
	return c
}

// Entity est l'unité élémentaire d'un relevé.
//
// Key est unique dans un relevé et stable d'une machine à l'autre
// (ex. "runtime:dotnet:microsoft.netcore.app:x64:8.0.11"). Les entités qui
// coexistent en plusieurs versions portent la version dans la clé ; le moteur
// de diff les rapproche ensuite via Group().
type Entity struct {
	Key       string            `json:"key"`
	Category  string            `json:"category"`
	Kind      string            `json:"kind"`
	Name      string            `json:"name"`
	Version   string            `json:"version,omitempty"`
	Publisher string            `json:"publisher,omitempty"`
	Arch      string            `json:"arch,omitempty"`
	Source    string            `json:"source,omitempty"`
	Attrs     map[string]string `json:"attrs,omitempty"`
}

// Group renvoie la clé de rapprochement d'une entité, indépendante de sa version.
func (e Entity) Group() string {
	return strings.ToLower(e.Category + "|" + e.Kind + "|" + e.Name + "|" + e.Arch)
}

// Attr renvoie un attribut ou "".
func (e Entity) Attr(k string) string {
	if e.Attrs == nil {
		return ""
	}
	return e.Attrs[k]
}

// Warning signale un problème de collecte non bloquant.
type Warning struct {
	Collector string `json:"collector"`
	Level     string `json:"level"` // info, warn, error
	Message   string `json:"message"`
}

// CollectorRun résume l'exécution d'un collecteur.
type CollectorRun struct {
	Name       string `json:"name"`
	DurationMs int64  `json:"duration_ms"`
	Entities   int    `json:"entities"`
	Status     string `json:"status"` // ok, partial, timeout, error, skipped, unsupported
	Error      string `json:"error,omitempty"`
	NeedsAdmin bool   `json:"needs_admin,omitempty"`
}

// Host décrit la machine relevée.
type Host struct {
	Hostname         string `json:"hostname"`
	Domain           string `json:"domain,omitempty"`
	User             string `json:"user,omitempty"`
	OSName           string `json:"os_name,omitempty"`
	OSDisplayVersion string `json:"os_display_version,omitempty"`
	OSBuild          string `json:"os_build,omitempty"`
	OSEdition        string `json:"os_edition,omitempty"`
	OSInstallType    string `json:"os_install_type,omitempty"` // Client, Server
	Arch             string `json:"arch"`                      // architecture native
	ProcessArch      string `json:"process_arch"`
	Elevated         bool   `json:"elevated"`
	Manufacturer     string `json:"manufacturer,omitempty"`
	Model            string `json:"model,omitempty"`
}

// Snapshot est un relevé complet.
type Snapshot struct {
	Schema      int            `json:"schema"`
	Tool        string         `json:"tool"`
	ToolVersion string         `json:"tool_version"`
	CreatedAt   time.Time      `json:"created_at"`
	Label       string         `json:"label,omitempty"`
	Host        Host           `json:"host"`
	Collectors  []CollectorRun `json:"collectors"`
	Entities    []Entity       `json:"entities"`
	Warnings    []Warning      `json:"warnings,omitempty"`
	// ContainsKeys indique que des clés de licence complètes sont présentes :
	// l'écriture sur disque exige alors un chiffrement.
	ContainsKeys bool `json:"contains_keys,omitempty"`
	// Degraded indique un relevé sans droits administrateur.
	Degraded bool `json:"degraded,omitempty"`
}

// Name renvoie un nom lisible pour le relevé.
func (s *Snapshot) Name() string {
	if s.Label != "" {
		return s.Label
	}
	if s.Host.Hostname != "" {
		return s.Host.Hostname
	}
	return "relevé"
}

// Normalize trie les entités et les avertissements pour une sortie déterministe
// et dédoublonne les clés (la dernière occurrence gagne, avec un suffixe sinon).
func (s *Snapshot) Normalize() {
	seen := make(map[string]int, len(s.Entities))
	out := s.Entities[:0]
	for _, e := range s.Entities {
		e.Key = strings.ToLower(e.Key)
		if n, ok := seen[e.Key]; ok {
			seen[e.Key] = n + 1
			e.Key = e.Key + "#" + itoa(n+1)
		} else {
			seen[e.Key] = 1
		}
		if len(e.Attrs) == 0 {
			e.Attrs = nil
		}
		out = append(out, e)
	}
	s.Entities = out
	sort.SliceStable(s.Entities, func(i, j int) bool { return s.Entities[i].Key < s.Entities[j].Key })
	sort.SliceStable(s.Warnings, func(i, j int) bool {
		if s.Warnings[i].Collector != s.Warnings[j].Collector {
			return s.Warnings[i].Collector < s.Warnings[j].Collector
		}
		return s.Warnings[i].Message < s.Warnings[j].Message
	})
	sort.SliceStable(s.Collectors, func(i, j int) bool { return s.Collectors[i].Name < s.Collectors[j].Name })
}

// ByCategory renvoie les entités d'une catégorie.
func (s *Snapshot) ByCategory(cat string) []Entity {
	var out []Entity
	for _, e := range s.Entities {
		if e.Category == cat {
			out = append(out, e)
		}
	}
	return out
}

// Index renvoie les entités indexées par clé.
func (s *Snapshot) Index() map[string]Entity {
	m := make(map[string]Entity, len(s.Entities))
	for _, e := range s.Entities {
		m[e.Key] = e
	}
	return m
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// MakeKey construit une clé à partir de segments (minuscules, ':' interdit dans les segments).
func MakeKey(parts ...string) string {
	clean := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToLower(strings.TrimSpace(p))
		p = strings.ReplaceAll(p, ":", "_")
		clean = append(clean, p)
	}
	return strings.Join(clean, ":")
}
