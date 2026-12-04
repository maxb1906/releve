package alerts

import (
	"strings"
	"testing"
	"time"

	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/snapshot"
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

func TestLicenseAlerts(t *testing.T) {
	var got []string
	add := func(sev, cat, rule, title, detail, key string) { got = append(got, rule) }
	licenseAlerts(snapshot.Entity{Kind: "windows", Name: "Windows 11 Pro", Attrs: map[string]string{"status": "Période de grâce initiale", "channel": "Volume:GVLK", "grace_minutes": "43200", "kms_host": "kms.exemple.be"}}, add)
	licenseAlerts(snapshot.Entity{Kind: "office", Name: "Office 16, Office16ProPlus2019R_Retail edition", Attrs: map[string]string{"status": "Activé", "channel": "Retail"}}, add)
	licenseAlerts(snapshot.Entity{Kind: "windows", Name: "Windows 11 Pro", Attrs: map[string]string{"status": "Activé", "channel": "OEM"}}, add)
	want := "license-not-activated license-grace license-kms license-channel"
	if strings.Join(got, " ") != want {
		t.Fatalf("%v", got)
	}
}
