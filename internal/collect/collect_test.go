package collect

import (
	"context"
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/snapshot"
)

type fake struct {
	name  string
	delay time.Duration
	panic bool
	n     int
}

func (f fake) Name() string     { return f.name }
func (f fake) NeedsAdmin() bool { return false }
func (f fake) Collect(ctx context.Context, _ *Options) ([]Entity, []Warning) {
	if f.panic {
		panic("boum")
	}
	select {
	case <-time.After(f.delay):
	case <-ctx.Done():
		return nil, nil
	}
	var out []Entity
	for i := 0; i < f.n; i++ {
		out = append(out, Entity{Key: snapshot.MakeKey("software", f.name, string(rune('a'+i))), Category: "software", Name: f.name})
	}
	return out, nil
}

func TestRunIsolatesFailures(t *testing.T) {
	cs := []Collector{
		fake{name: "ok", n: 3},
		fake{name: "lent", delay: 5 * time.Second, n: 1},
		fake{name: "panique", panic: true},
	}
	start := time.Now()
	s := Run(context.Background(), cs, &Options{Timeout: 200 * time.Millisecond}, nil)
	if time.Since(start) > 2*time.Second {
		t.Fatal("le délai n'a pas été respecté")
	}
	status := map[string]string{}
	for _, r := range s.Collectors {
		status[r.Name] = r.Status
	}
	if status["ok"] != "ok" || status["lent"] != "timeout" || status["panique"] != "partial" {
		t.Fatalf("statuts inattendus : %v", status)
	}
	if len(s.Entities) != 3 {
		t.Fatalf("attendu 3 entités, obtenu %d", len(s.Entities))
	}
	if s.Entities[0].Source != "ok" {
		t.Fatal("source non renseignée")
	}
}

func TestFilter(t *testing.T) {
	cs := []Collector{fake{name: "a"}, fake{name: "b"}, fake{name: "c"}}
	s := Run(context.Background(), cs, &Options{Only: []string{"a", "b"}, Skip: []string{"b"}}, nil)
	if len(s.Collectors) != 1 || s.Collectors[0].Name != "a" {
		t.Fatalf("filtre : %+v", s.Collectors)
	}
}
