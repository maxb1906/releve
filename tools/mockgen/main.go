// Commande mockgen : génère le jeu de démonstration de l'aperçu navigateur du frontend
// (frontend/src/lib/mock/data.json), à partir du paquet demo et des vrais moteurs Go.
//
//	go run ./tools/mockgen
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/diff"
	"github.com/maxb1906/releve/internal/fleet"
	"github.com/maxb1906/releve/internal/snapshot"
)

func main() {
	now := time.Now()
	a, b := demo.Snapshots()
	snaps := map[string]*snapshot.Snapshot{"s1": a, "s2": b}
	out := map[string]any{}
	sums := []map[string]any{}
	al := map[string]any{}
	for _, id := range []string{"s1", "s2"} {
		s := snaps[id]
		counts := map[string]int{}
		for _, e := range s.Entities {
			counts[e.Category]++
		}
		as := alerts.Compute(s, alerts.DefaultThresholds, now)
		al[id] = as
		sums = append(sums, map[string]any{"id": id, "name": s.Name(), "path": "", "created_at": s.CreatedAt, "host": s.Host,
			"entities": len(s.Entities), "counts": counts, "alerts": alerts.Count(as), "degraded": s.Degraded, "has_focus": []string{"pharmagest.exe"}})
	}
	cmp := map[string]any{}
	for _, pair := range [][2]string{{"s1", "s2"}, {"s2", "s1"}} {
		for _, same := range []bool{false, true} {
			for _, noise := range []bool{false, true} {
				for _, focusOnly := range []bool{false, true} {
					o := diff.Options{IncludeSame: same, KeepNoise: noise}
					if focusOnly {
						o.Categories = []string{"focus"}
						o.IgnoreAttrs = []string{"candidates", "depth", "parent"}
					}
					cmp[fmt.Sprintf("%s|%s|%v|%v|%v", pair[0], pair[1], same, noise, focusOnly)] = diff.Compare(snaps[pair[0]], snaps[pair[1]], o)
				}
			}
		}
	}
	out["summaries"], out["snapshots"], out["alerts"], out["compare"] = sums, snaps, al, cmp
	out["fleet"] = map[string]any{"fleet": fleet.Build(demo.Fleet(), nil, 90, now), "dir": "(démonstration)"}
	f, err := os.Create("frontend/src/lib/mock/data.json")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(out); err != nil {
		panic(err)
	}
	fmt.Println("écrit frontend/src/lib/mock/data.json")
}
