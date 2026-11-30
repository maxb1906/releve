package alerts

import (
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/demo"
)

func TestDemoAlerts(t *testing.T) {
	_, b := demo.Snapshots()
	now := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	as := Compute(b, DefaultThresholds, now)
	rules := map[string]bool{}
	for _, a := range as {
		rules[a.Rule] = true
		t.Logf("%s %s — %s", a.Severity, a.Title, a.Detail)
	}
	for _, want := range []string{"cert-expiring", "cert-sha1", "cert-root-added", "eol", "java-duplicates", "java-path", "path-missing", "focus-missing", "focus-shadowed"} {
		if !rules[want] {
			t.Errorf("règle %s absente", want)
		}
	}
	if as[0].Severity != Critical {
		t.Error("tri par gravité")
	}
}
