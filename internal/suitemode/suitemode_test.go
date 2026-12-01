package suitemode

import (
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/socle/v2/suite"
)

func TestResultFromAlerts(t *testing.T) {
	snap := &snapshot.Snapshot{CreatedAt: time.Now(), Host: snapshot.Host{Hostname: "PC-01", OSName: "Windows 11 Pro"}, Degraded: true}
	al := []alerts.Alert{
		{Severity: alerts.Critical, Rule: "eol", Title: "Fin de vie : Java 8", Category: "runtime", EntityKey: "k1"},
		{Severity: alerts.Warning, Rule: "tls-legacy", Title: "TLS 1.0 explicitement activé"},
		{Severity: alerts.Info, Rule: "degraded", Title: "Relevé sans droits administrateur"},
		{Severity: alerts.Info, Rule: "inconnue", Title: "Autre"},
	}
	r := result(snap, al, "x.html", suite.NewEmitter(nil))
	if len(r.Findings) != 3 || r.Counts.High != 1 || r.Counts.Medium != 1 || r.Counts.Info != 1 || len(r.Gaps) != 1 {
		t.Fatalf("%+v", r)
	}
	if r.Findings[0].Title.EN != "End of life: Java 8" || r.Findings[1].Title.EN != "Legacy TLS explicitly enabled (TLS 1.0 explicitement activé)" || r.Findings[2].Title.EN != "Autre" {
		t.Errorf("%q / %q / %q", r.Findings[0].Title.EN, r.Findings[1].Title.EN, r.Findings[2].Title.EN)
	}
	if r.Host.Name != "PC-01" {
		t.Error(r.Host)
	}
}

func TestRuleLabelsNL(t *testing.T) {
	for k := range ruleEN {
		if ruleNL[k] == "" {
			t.Errorf("règle %q sans libellé néerlandais", k)
		}
	}
}
