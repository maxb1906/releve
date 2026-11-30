// Package collect définit l'interface commune des collecteurs et les exécute
// en parallèle, chacun avec son délai, sans qu'un échec n'interrompe le relevé.
package collect

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"sync"
	"time"

	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/version"
)

// Entity et Warning sont réexportés pour alléger l'écriture des collecteurs.
type (
	Entity  = snapshot.Entity
	Warning = snapshot.Warning
)

// ErrUnsupported est renvoyée (via un avertissement) par les stubs hors Windows.
var ErrUnsupported = errors.New("collecteur disponible uniquement sous Windows")

// Options règle la collecte.
type Options struct {
	// IncludeKeys inclut les clés de licence complètes (export chiffré obligatoire).
	IncludeKeys bool
	// Timeout par collecteur (0 = défaut du collecteur, sinon 60 s).
	Timeout time.Duration
	// Only restreint aux collecteurs nommés (vide = tous).
	Only []string
	// Skip exclut des collecteurs nommés.
	Skip []string
	// PortablePaths ajoute des chemins au scan des exécutables portables.
	PortablePaths []string
	// PortableExclude exclut des chemins (préfixes, insensibles à la casse).
	PortableExclude []string
	// FocusExes liste les exécutables à analyser (résolution des DLL).
	FocusExes []string
	// ExtraDLLs ajoute des DLL à relever dans System32/SysWOW64.
	ExtraDLLs []string
	// Elevated est renseigné par le moteur.
	Elevated bool
	// Label est le libellé libre du relevé.
	Label string
}

// Collector est l'interface commune à tous les collecteurs.
type Collector interface {
	Name() string
	NeedsAdmin() bool
	Collect(ctx context.Context, opts *Options) ([]Entity, []Warning)
}

// TimeoutHint permet à un collecteur lent de demander un délai plus long.
type TimeoutHint interface {
	DefaultTimeout() time.Duration
}

// Progress est appelé à chaque fin de collecteur.
type Progress func(name string, done, total int, run snapshot.CollectorRun)

// HostInfoFunc remplit les informations machine (implémentation par OS).
var HostInfoFunc = func() snapshot.Host {
	h, _ := os.Hostname()
	return snapshot.Host{Hostname: h, Arch: runtime.GOARCH, ProcessArch: runtime.GOARCH}
}

const defaultTimeout = 60 * time.Second

// Run exécute les collecteurs et assemble le relevé.
func Run(ctx context.Context, collectors []Collector, opts *Options, progress Progress) *snapshot.Snapshot {
	if opts == nil {
		opts = &Options{}
	}
	host := HostInfoFunc()
	opts.Elevated = host.Elevated
	selected := filter(collectors, opts)

	snap := &snapshot.Snapshot{
		Schema:      snapshot.SchemaVersion,
		Tool:        version.Tool,
		ToolVersion: version.Version,
		CreatedAt:   time.Now().UTC().Truncate(time.Second),
		Host:        host,
		Label:       opts.Label,
		Degraded:    !host.Elevated,
	}

	type result struct {
		run      snapshot.CollectorRun
		entities []Entity
		warnings []Warning
	}
	results := make(chan result, len(selected))
	var wg sync.WaitGroup
	for _, c := range selected {
		wg.Add(1)
		go func(c Collector) {
			defer wg.Done()
			r := runOne(ctx, c, opts)
			results <- result{r.run, r.entities, r.warnings}
		}(c)
	}
	go func() { wg.Wait(); close(results) }()

	done := 0
	for r := range results {
		done++
		snap.Collectors = append(snap.Collectors, r.run)
		snap.Entities = append(snap.Entities, r.entities...)
		snap.Warnings = append(snap.Warnings, r.warnings...)
		if progress != nil {
			progress(r.run.Name, done, len(selected), r.run)
		}
	}
	for _, e := range snap.Entities {
		if e.Category == snapshot.CatLicense && e.Attr("key_full") == "true" {
			snap.ContainsKeys = true
		}
	}
	snap.Normalize()
	return snap
}

type oneResult struct {
	run      snapshot.CollectorRun
	entities []Entity
	warnings []Warning
}

func runOne(parent context.Context, c Collector, opts *Options) (res oneResult) {
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
		if h, ok := c.(TimeoutHint); ok {
			timeout = h.DefaultTimeout()
		}
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	start := time.Now()
	res.run = snapshot.CollectorRun{Name: c.Name(), NeedsAdmin: c.NeedsAdmin()}

	type out struct {
		e []Entity
		w []Warning
	}
	ch := make(chan out, 1)
	go func() {
		defer func() {
			if p := recover(); p != nil {
				ch <- out{w: []Warning{{Collector: c.Name(), Level: "error",
					Message: fmt.Sprintf("panique interceptée : %v\n%s", p, firstLines(string(debug.Stack()), 12))}}}
			}
		}()
		e, w := c.Collect(ctx, opts)
		ch <- out{e, w}
	}()

	select {
	case o := <-ch:
		res.entities, res.warnings = o.e, o.w
		res.run.Status = "ok"
		for _, w := range o.w {
			switch {
			case w.Message == ErrUnsupported.Error():
				res.run.Status = "unsupported"
			case w.Level == "error" && res.run.Status == "ok":
				res.run.Status = "partial"
			}
		}
		if ctx.Err() != nil && res.run.Status == "ok" {
			res.run.Status = "partial"
		}
	case <-ctx.Done():
		res.run.Status = "timeout"
		res.run.Error = fmt.Sprintf("délai de %s dépassé", timeout)
		res.warnings = []Warning{{Collector: c.Name(), Level: "error", Message: res.run.Error}}
	}
	for i := range res.warnings {
		if res.warnings[i].Collector == "" {
			res.warnings[i].Collector = c.Name()
		}
		if res.warnings[i].Level == "" {
			res.warnings[i].Level = "warn"
		}
	}
	for i := range res.entities {
		if res.entities[i].Source == "" {
			res.entities[i].Source = c.Name()
		}
	}
	if c.NeedsAdmin() && !opts.Elevated && res.run.Status == "ok" {
		res.run.Status = "partial"
		res.warnings = append(res.warnings, Warning{Collector: c.Name(), Level: "info",
			Message: "exécuté sans droits administrateur : résultats partiels"})
	}
	res.run.DurationMs = time.Since(start).Milliseconds()
	res.run.Entities = len(res.entities)
	return res
}

func firstLines(s string, n int) string {
	lines := 0
	for i, r := range s {
		if r == '\n' {
			lines++
			if lines == n {
				return s[:i]
			}
		}
	}
	return s
}

func filter(cs []Collector, opts *Options) []Collector {
	in := func(list []string, n string) bool {
		for _, x := range list {
			if x == n {
				return true
			}
		}
		return false
	}
	var out []Collector
	for _, c := range cs {
		if len(opts.Only) > 0 && !in(opts.Only, c.Name()) {
			continue
		}
		if in(opts.Skip, c.Name()) {
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// Unsupported renvoie l'avertissement standard des stubs non-Windows.
func Unsupported(name string) ([]Entity, []Warning) {
	return nil, []Warning{{Collector: name, Level: "info", Message: ErrUnsupported.Error()}}
}
