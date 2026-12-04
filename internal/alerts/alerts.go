// Package alerts calcule les alertes d'un relevé : certificats expirés ou proches
// de l'expiration, runtimes en fin de vie, PATH cassé, doublons Java, pièges ERP…
// Le calcul se fait à la lecture (seuils réglables), pas à la collecte.
package alerts

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/eol"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vers"
)

// Gravités.
const (
	Critical = "critical"
	Warning  = "warning"
	Info     = "info"
)

// Alert est une alerte.
type Alert struct {
	Severity  string `json:"severity"`
	Category  string `json:"category"`
	Rule      string `json:"rule"`
	Title     string `json:"title"`
	Detail    string `json:"detail,omitempty"`
	EntityKey string `json:"entity_key,omitempty"`
}

// Thresholds règle les seuils.
type Thresholds struct {
	CertCriticalDays int `json:"cert_critical_days"`
	CertWarningDays  int `json:"cert_warning_days"`
	EOLWarningDays   int `json:"eol_warning_days"`
}

// DefaultThresholds : 30 / 90 jours pour les certificats, 180 jours pour les fins de vie.
var DefaultThresholds = Thresholds{CertCriticalDays: 30, CertWarningDays: 90, EOLWarningDays: 180}

// Compute calcule les alertes d'un relevé à la date now.
func Compute(s *snapshot.Snapshot, th Thresholds, now time.Time) []Alert {
	if th.CertCriticalDays <= 0 {
		th.CertCriticalDays = DefaultThresholds.CertCriticalDays
	}
	if th.CertWarningDays <= 0 {
		th.CertWarningDays = DefaultThresholds.CertWarningDays
	}
	if th.EOLWarningDays <= 0 {
		th.EOLWarningDays = DefaultThresholds.EOLWarningDays
	}
	var out []Alert
	add := func(sev, cat, rule, title, detail, key string) {
		out = append(out, Alert{Severity: sev, Category: cat, Rule: rule, Title: title, Detail: detail, EntityKey: key})
	}
	javaCount := 0
	for _, e := range s.Entities {
		switch e.Category {
		case snapshot.CatCert:
			certAlerts(e, th, now, add)
		case snapshot.CatRuntime:
			if e.Kind == "java" {
				javaCount++
			}
			runtimeAlerts(e, th, now, add)
		case snapshot.CatSoftware:
			softwareAlerts(e, th, now, add)
		case snapshot.CatEnv:
			envAlerts(e, add)
		case snapshot.CatDLL:
			if e.Attr("redirect") == "true" {
				add(Warning, e.Category, "dll-injection", "Injection de DLL active : "+e.Name, e.Version, e.Key)
			}
		case snapshot.CatLicense:
			licenseAlerts(e, add)
		case snapshot.CatFocus:
			switch e.Attr("status") {
			case "missing":
				add(Critical, e.Category, "focus-missing", "DLL introuvable : "+e.Name, "requise par "+e.Attr("exe"), e.Key)
			case "arch-mismatch":
				add(Critical, e.Category, "focus-arch", "Architecture incompatible : "+e.Name, e.Attr("resolved")+" ("+e.Attr("note")+")", e.Key)
			case "shadowed":
				add(Warning, e.Category, "focus-shadowed", "DLL masquée : "+e.Name, e.Attr("resolved")+" — "+e.Attr("note"), e.Key)
			}
		}
	}
	if javaCount > 1 {
		add(Warning, snapshot.CatRuntime, "java-duplicates", fmt.Sprintf("%d installations Java", javaCount), "vérifiez laquelle gagne dans le PATH et JAVA_HOME", "")
	}
	// Windows lui-même.
	if p, c := eol.WindowsCycle(s.Host.OSName, s.Host.OSDisplayVersion, s.Host.OSEdition, s.Host.OSInstallType); p != "" {
		if st, ok := eol.Check(p, c, now); ok {
			eolAlert(s.Host.OSName+" "+s.Host.OSDisplayVersion, st, th, add, snapshot.CatLicense, "")
		}
	}
	for _, c := range s.Collectors {
		if c.Status == "timeout" || c.Status == "error" {
			add(Info, "", "collector", "Collecteur "+c.Name+" incomplet", c.Error, "")
		}
	}
	if s.Degraded {
		add(Info, "", "degraded", "Relevé sans droits administrateur", "pilotes, clés privées LocalMachine et autres profils peuvent être incomplets", "")
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i].Severity) < rank(out[j].Severity) })
	return out
}

func rank(s string) int {
	switch s {
	case Critical:
		return 0
	case Warning:
		return 1
	}
	return 2
}

type adder func(sev, cat, rule, title, detail, key string)

func certAlerts(e snapshot.Entity, th Thresholds, now time.Time, add adder) {
	store := strings.ToLower(e.Attr("store"))
	if store == "disallowed" {
		return
	}
	na, err := time.Parse(time.RFC3339, e.Attr("not_after"))
	where := e.Attr("location") + `\` + e.Attr("store")
	if err == nil {
		days := int(na.Sub(now).Hours() / 24)
		isRoot := store == "root" || store == "authroot"
		switch {
		case !now.Before(na):
			sev := Critical
			if isRoot || e.Attr("root_origin") == "microsoft" {
				sev = Info // Windows conserve d'anciennes racines expirées
			}
			add(sev, e.Category, "cert-expired", "Certificat expiré : "+e.Name, fmt.Sprintf("%s — expiré le %s", where, na.Format("02/01/2006")), e.Key)
		case days < th.CertCriticalDays:
			add(Critical, e.Category, "cert-expiring", fmt.Sprintf("Certificat expirant dans %d jours : %s", days, e.Name), where, e.Key)
		case days < th.CertWarningDays:
			add(Warning, e.Category, "cert-expiring", fmt.Sprintf("Certificat expirant dans %d jours : %s", days, e.Name), where, e.Key)
		}
	}
	if strings.HasPrefix(strings.ToUpper(e.Attr("sig_alg")), "SHA1") && e.Attr("self_signed") != "true" {
		add(Warning, e.Category, "cert-sha1", "Signature SHA-1 : "+e.Name, where, e.Key)
	}
	if store == "root" && e.Attr("root_origin") == "added" {
		add(Warning, e.Category, "cert-root-added", "Racine ajoutée hors programme Microsoft : "+e.Name, where+" — inspection TLS, AC interne ou ajout manuel", e.Key)
	}
}

func eolAlert(label string, st eol.Status, th Thresholds, add adder, cat, key string) {
	switch {
	case st.Expired:
		d := "cycle " + st.Cycle
		if st.EOL != "" {
			d += " — fin de support le " + fmtDate(st.EOL)
		}
		add(Critical, cat, "eol", "Fin de vie : "+label, d, key)
	case st.EOL != "" && st.DaysLeft < th.EOLWarningDays:
		add(Warning, cat, "eol-soon", fmt.Sprintf("Fin de vie dans %d jours : %s", st.DaysLeft, label), "cycle "+st.Cycle+" — "+fmtDate(st.EOL), key)
	}
}

func fmtDate(d string) string {
	if t, err := time.Parse("2006-01-02", d); err == nil {
		return t.Format("02/01/2006")
	}
	return d
}

func runtimeAlerts(e snapshot.Entity, th Thresholds, now time.Time, add adder) {
	product, version := "", e.Version
	switch e.Kind {
	case "java":
		product = eol.JavaProduct(e.Attr("vendor"))
		if product == "" {
			product = eol.JavaProduct(vendorFromName(e.Name))
		}
	case "dotnet":
		product = "dotnet"
	case "dotnetfx":
		product = "dotnetfx"
	case "python":
		product = "python"
	case "node":
		product = "nodejs"
	case "powershell":
		if e.Name == "PowerShell 7" {
			product = "powershell"
		}
	case "vcredist":
		product = "vcredist"
		version = strings.TrimPrefix(e.Name, "Visual C++ ")
	case "sqlclient":
		if strings.Contains(strings.ToLower(e.Name), "native client") {
			product, version = "sqlncli", strconv.Itoa(vers.Major(e.Version))
		}
	case "odbc-driver":
		if e.Attr("missing_file") == "true" {
			add(Critical, e.Category, "odbc-missing", "Pilote ODBC déclaré mais fichier absent : "+e.Name, e.Attr("driver"), e.Key)
		}
		if strings.Contains(strings.ToLower(e.Name), "native client") {
			product, version = "sqlncli", strconv.Itoa(vers.Major(e.Version))
		}
	case "oledb":
		if e.Attr("missing_file") == "true" {
			add(Warning, e.Category, "oledb-missing", "Fournisseur OLE DB déclaré mais DLL absente : "+e.Name, e.Attr("dll"), e.Key)
		}
	case "path-winner":
		if n, _ := strconv.Atoi(e.Attr("occurrences")); n > 1 && strings.HasPrefix(e.Name, "java") {
			add(Warning, e.Category, "java-path", fmt.Sprintf("%d java.exe dans le PATH", n), "celui qui gagne : "+e.Attr("path"), e.Key)
		}
	}
	if product == "" || version == "" {
		return
	}
	if st, ok := eol.Check(product, version, now); ok {
		label := e.Name
		if e.Version != "" && !strings.Contains(label, e.Version) {
			label += " " + e.Version
		}
		if e.Arch != "" {
			label += " (" + e.Arch + ")"
		}
		eolAlert(label, st, th, add, e.Category, e.Key)
	}
}

// softwareAlerts : fins de support des logiciels courants reconnus par
// alias (eol.Software) et vulnérabilités activement exploitées (vuln).
func softwareAlerts(e snapshot.Entity, th Thresholds, now time.Time, add adder) {
	if e.Version == "" {
		return
	}
	if p := eol.Software(e.Name); p != "" {
		if st, ok := eol.Check(p, e.Version, now); ok {
			label := e.Name
			if !strings.Contains(label, e.Version) {
				label += " " + e.Version
			}
			eolAlert(label, st, th, add, e.Category, e.Key)
		}
	}
	vulnAlerts(e, add)
}

func vendorFromName(n string) string {
	if i := strings.LastIndex(n, "("); i >= 0 {
		return strings.TrimSuffix(n[i+1:], ")")
	}
	return ""
}

func envAlerts(e snapshot.Entity, add adder) {
	switch e.Kind {
	case "path":
		if e.Attr("exists") == "false" {
			add(Warning, e.Category, "path-missing", "Entrée du PATH inexistante : "+e.Name, "PATH "+e.Attr("scope"), e.Key)
		}
		if d := e.Attr("duplicate_of"); d != "" {
			add(Info, e.Category, "path-duplicate", "Entrée du PATH en double : "+e.Name, "déjà en position "+d, e.Key)
		}
		if e.Attr("quoted") == "true" {
			add(Warning, e.Category, "path-quoted", "Entrée du PATH entre guillemets : "+e.Name, "certaines applications ne la reconnaissent pas", e.Key)
		}
	case "tls":
		if strings.Contains(e.Name, "TLS 1.2") && strings.HasPrefix(e.Version, "désactivé") {
			add(Critical, e.Category, "tls12-disabled", e.Name+" "+e.Version, "la plupart des services modernes exigent TLS 1.2", e.Key)
		}
		if (strings.Contains(e.Name, "SSL") || strings.Contains(e.Name, "TLS 1.0")) && e.Version == "activé" {
			add(Info, e.Category, "tls-legacy", e.Name+" explicitement activé", "", e.Key)
		}
	case "tls-dotnet":
		if strings.Contains(e.Name, "v4.0.30319 SchUseStrongCrypto") && e.Version != "1" {
			add(Info, e.Category, "dotnet-strongcrypto", e.Name+" = "+e.Version, "les applications .NET 4.x ciblant un ancien framework peuvent négocier TLS 1.0", e.Key)
		}
	case "codepage":
		if strings.HasPrefix(e.Name, "Bêta : UTF-8") && e.Version == "oui" {
			add(Warning, e.Category, "utf8-beta", "Option bêta « UTF-8 pour Unicode » activée", "piège classique des logiciels ANSI (accents, exports CSV)", e.Key)
		}
	case "uac":
		if e.Version == "désactivé" || e.Version == "élever sans demander" {
			add(Warning, e.Category, "uac", "UAC : "+e.Version, "", e.Key)
		}
	}
}

// Count renvoie le nombre d'alertes par gravité.
func Count(as []Alert) map[string]int {
	m := map[string]int{Critical: 0, Warning: 0, Info: 0}
	for _, a := range as {
		m[a.Severity]++
	}
	return m
}
