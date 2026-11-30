package focus

import (
	"context"
	"os"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector analyse les exécutables passés en option (--focus) et range le résultat
// dans le relevé, pour pouvoir le comparer d'un poste à l'autre.
type Collector struct{}

func (Collector) Name() string                  { return "focus" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 120 * time.Second }

func (c Collector) Collect(ctx context.Context, opts *collect.Options) ([]collect.Entity, []collect.Warning) {
	if len(opts.FocusExes) == 0 {
		return nil, nil
	}
	env, err := LocalEnv()
	if err != nil {
		return collect.Unsupported(c.Name())
	}
	var out []collect.Entity
	var warns []collect.Warning
	for _, exe := range opts.FocusExes {
		if ctx.Err() != nil {
			break
		}
		r, err := Analyze(OSFS{}, env, exe)
		if err != nil {
			warns = append(warns, collect.Warning{Level: "error", Message: err.Error()})
			continue
		}
		out = append(out, Entities(r, os.Getenv("USERPROFILE"))...)
	}
	return out, warns
}
