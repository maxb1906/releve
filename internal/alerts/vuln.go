package alerts

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/vuln"
)

// vulnAlerts : vulnérabilités activement exploitées (KEV) dont la plage de
// versions NVD couvre la version installée. Sévérité « possible » : un
// correctif rétroporté ou une version mal déclarée peut fausser le
// rapprochement, d'où le libellé prudent.
func vulnAlerts(e snapshot.Entity, add adder) {
	m := vuln.Match(e.Name, e.Version)
	if len(m) == 0 {
		return
	}
	ids := make([]string, 0, 5)
	for i, v := range m {
		if i == 5 {
			ids = append(ids, fmt.Sprintf("+%d", len(m)-5))
			break
		}
		ids = append(ids, v.CVE)
	}
	add(Critical, e.Category, "kev", fmt.Sprintf("Vulnérabilités exploitées possibles (%d) : %s %s", len(m), e.Name, e.Version),
		strings.Join(ids, ", ")+" — catalogue CISA KEV du "+fmtDate(vuln.GeneratedAt())+" ; mettre à jour", e.Key)
}

// licenseAlerts : activation, période de grâce, canal à rapprocher du
// contrat et client KMS. Pas de verdict de conformité juridique.
func licenseAlerts(e snapshot.Entity, add adder) {
	if e.Kind != "windows" && e.Kind != "office" {
		return
	}
	st, ch := e.Attr("status"), e.Attr("channel")
	if st != "" && st != "Activé" {
		add(Warning, e.Category, "license-not-activated", e.Name+" non activé", st+" — canal "+ch, e.Key)
		if g, err := strconv.Atoi(e.Attr("grace_minutes")); err == nil && g > 0 {
			add(Warning, e.Category, "license-grace", fmt.Sprintf("Période de grâce, %d jours restants : %s", g/1440, e.Name), "activer avant l'échéance", e.Key)
		}
	}
	if ch == "Volume:GVLK" {
		host := e.Attr("kms_host")
		if host == "" {
			host = e.Attr("kms_host_configured")
		}
		if host == "" {
			host = "découvert par DNS (_vlmcs)"
		}
		add(Info, e.Category, "license-kms", "Client KMS : "+e.Name, "hôte "+host+" — vérifier que cet hôte KMS est bien celui de l'organisation", e.Key)
	}
	if e.Kind == "office" && (ch == "Retail" || ch == "OEM") && strings.Contains(strings.ToLower(e.Name), "proplus") && !strings.Contains(strings.ToLower(e.Name), "o365") {
		add(Info, e.Category, "license-channel", "Édition en volume avec une clé "+ch+" : "+e.Name, "à rapprocher du contrat de licences", e.Key)
	}
}
