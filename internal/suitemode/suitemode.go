// Package suitemode implémente « releve suite » : le contrat de la console
// Géomètre (github.com/maxb1906/socle/suite). Relevé en lecture seule et sans
// réseau, sans interface : le relevé .releve (clés de licence masquées,
// jamais exportées) et l'inventaire HTML dans --out, les alertes dans
// result.json.
package suitemode

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/maxb1906/socle/suite"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/collect/all"
	"github.com/maxb1906/releve/internal/report"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/version"
)

// Tool est Relevé vu par la console.
type Tool struct{}

// Manifest implémente suite.Tool.
func (Tool) Manifest() suite.Manifest {
	return suite.Manifest{
		Tool: "releve", Version: version.Version, Domain: "applicatif", Scope: suite.ScopeMachine,
		Profiles: []suite.Profile{{
			ID:        "rapide",
			Label:     suite.T("Inventaire applicatif (snapshot)", "Application inventory (snapshot)"),
			Admin:     suite.AdminRecommended,
			Remote:    true,
			DurationS: 60,
			// timeout : délai par collecteur ; skip : collecteurs à ignorer.
			Params:    map[string]any{"timeout": "60s", "skip": ""},
			Footprint: suite.T("Lecture seule (registre, WMI, fichiers) ; aucun accès réseau.", "Read-only (registry, WMI, files); no network access."),
		}},
		Outputs: []string{"releve", "html"},
	}
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// Run implémente suite.Tool.
func (Tool) Run(ctx context.Context, req *suite.Request, em *suite.Emitter) (*suite.Result, error) {
	em.Phase("collect", suite.T("Collecte", "Collection"))
	opts := &collect.Options{Timeout: req.ParamDuration("timeout", 60*time.Second), Skip: req.ParamList("skip")}
	snap := collect.Run(ctx, all.Collectors(), opts, func(name string, done, total int, run snapshot.CollectorRun) {
		em.Log(suite.LevelInfo, fmt.Sprintf("%s: %s (%d)", name, run.Status, run.Entities))
		if total > 0 {
			em.Progress(90 * done / total)
		}
	})
	em.Phase("write", suite.T("Écriture du relevé et de l'inventaire", "Writing the snapshot and the inventory"))
	base := strings.Trim(unsafeName.ReplaceAllString(snap.Name(), "_"), "._") + "_" + snap.CreatedAt.Local().Format("20060102-1504")
	if err := snapshot.WriteFile(filepath.Join(req.Out, base+snapshot.Extension), snap, ""); err != nil {
		return nil, err
	}
	now := time.Now()
	html := base + ".html"
	f, err := os.Create(filepath.Join(req.Out, html))
	if err != nil {
		return nil, err
	}
	err = report.InventoryHTML(f, report.MaskSnapshot(snap), report.Options{Now: now, Thresholds: alerts.DefaultThresholds})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	return result(snap, alerts.Compute(snap, alerts.DefaultThresholds, now), html, em), nil
}

// ruleEN donne le libellé anglais des règles d'alerte (Relevé est en français).
var ruleEN = map[string]string{
	"dll-injection":         "Active DLL injection",
	"license-not-activated": "Product not activated",
	"focus-missing":         "DLL not found",
	"focus-arch":            "Incompatible architecture",
	"focus-shadowed":        "Shadowed DLL",
	"java-duplicates":       "Several Java installations",
	"collector":             "Incomplete collector",
	"degraded":              "Snapshot without administrator rights",
	"cert-expired":          "Expired certificate",
	"cert-expiring":         "Certificate about to expire",
	"cert-sha1":             "SHA-1 signature",
	"cert-root-added":       "Root CA added outside the Microsoft program",
	"eol":                   "End of life",
	"eol-soon":              "End of life soon",
	"odbc-missing":          "ODBC driver declared but file missing",
	"oledb-missing":         "OLE DB provider declared but DLL missing",
	"java-path":             "Several java.exe in the PATH",
	"path-missing":          "PATH entry does not exist",
	"path-duplicate":        "Duplicate PATH entry",
	"path-quoted":           "Quoted PATH entry",
	"tls12-disabled":        "TLS 1.2 disabled",
	"tls-legacy":            "Legacy TLS explicitly enabled",
	"dotnet-strongcrypto":   ".NET strong cryptography not enforced",
	"utf8-beta":             "Beta \"UTF-8 for Unicode\" option enabled",
	"uac":                   "UAC",
}

// english rend un titre d'alerte en anglais : libellé de la règle et objet
// (partie après « : ») ; sinon le titre français entre parenthèses.
func english(a alerts.Alert) string {
	label, ok := ruleEN[a.Rule]
	if !ok {
		return a.Title
	}
	if _, obj, found := strings.Cut(a.Title, " : "); found {
		return label + ": " + obj
	}
	return label + " (" + a.Title + ")"
}

func severity(s string) suite.Severity {
	switch s {
	case alerts.Critical:
		return suite.SevHigh
	case alerts.Warning:
		return suite.SevMedium
	}
	return suite.SevInfo
}

func result(snap *snapshot.Snapshot, al []alerts.Alert, html string, em *suite.Emitter) *suite.Result {
	res := &suite.Result{Host: suite.Host{Name: snap.Host.Hostname, OS: strings.TrimSpace(snap.Host.OSName + " " + snap.Host.OSDisplayVersion)}}
	for i, a := range al {
		if a.Rule == "degraded" {
			continue // lacune, pas un point d'attention
		}
		sev := severity(a.Severity)
		res.Counts.Add(sev)
		f := suite.Finding{ID: fmt.Sprintf("REL-%s-%03d", strings.ToUpper(a.Rule), i+1), Severity: sev, TitleKey: "alert." + a.Rule,
			Title: suite.T(a.Title, english(a)), Ref: html}
		if a.Detail != "" {
			f.Hint = suite.T(a.Detail, a.Detail)
		}
		if a.EntityKey != "" {
			f.Params = map[string]string{"entity": a.EntityKey, "category": a.Category}
		}
		res.Findings = append(res.Findings, f)
		em.Finding(f)
	}
	c := alerts.Count(al)
	res.Summary = suite.T(
		fmt.Sprintf("Relevé de %s : %d éléments inventoriés. Alertes : %d critique(s), %d avertissement(s).", snap.Name(), len(snap.Entities), c[alerts.Critical], c[alerts.Warning]),
		fmt.Sprintf("Snapshot of %s: %d items inventoried. Alerts: %d critical, %d warning(s).", snap.Name(), len(snap.Entities), c[alerts.Critical], c[alerts.Warning]))
	if snap.Degraded {
		res.Gaps = append(res.Gaps, suite.Gap{Reason: suite.GapNotAdmin, Impact: suite.T(
			"Relevé sans droits administrateur : pilotes, clés privées LocalMachine et autres profils peuvent être incomplets.",
			"Snapshot without administrator rights: drivers, LocalMachine private keys and other profiles may be incomplete.")})
	}
	for _, r := range snap.Collectors {
		if r.Status != "ok" && r.Error != "" {
			res.Gaps = append(res.Gaps, suite.Gap{Reason: suite.GapUnavailable, Impact: suite.T(
				"Collecteur "+r.Name+" incomplet : "+r.Error, "Collector "+r.Name+" incomplete: "+r.Error)})
		}
	}
	return res
}
