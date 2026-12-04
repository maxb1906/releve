package vuln

import (
	"regexp"
	"strings"
)

// Product relie un nom affiché à un produit CPE (« vendeur:produit ») et aux
// entrées KEV qui le concernent (pour le générateur).
type Product struct {
	CPE        string         // vendeur:produit NVD
	Name       *regexp.Regexp // nom affiché (programmes installés)
	Exclude    *regexp.Regexp
	KEVVendor  string // vendorProject du catalogue KEV (insensible à la casse)
	KEVProduct string // sous-chaîne du champ product KEV ("" : tous)
}

// Products : logiciels à fort risque suivis (navigateurs, lecteurs PDF,
// accès à distance, archiveurs, transfert de fichiers, sauvegarde).
var Products = []Product{
	{CPE: "google:chrome", Name: regexp.MustCompile(`(?i)^google chrome$`), KEVVendor: "Google", KEVProduct: "chrom"},
	{CPE: "mozilla:firefox", Name: regexp.MustCompile(`(?i)^mozilla firefox\b`), Exclude: regexp.MustCompile(`(?i)\besr\b`), KEVVendor: "Mozilla", KEVProduct: "firefox"},
	{CPE: "mozilla:firefox_esr", Name: regexp.MustCompile(`(?i)^mozilla firefox\b.*\besr\b`), KEVVendor: "Mozilla", KEVProduct: "firefox"},
	{CPE: "adobe:acrobat_reader_dc", Name: regexp.MustCompile(`(?i)^adobe acrobat reader\b`), KEVVendor: "Adobe", KEVProduct: "acrobat"},
	{CPE: "adobe:acrobat_dc", Name: regexp.MustCompile(`(?i)^adobe acrobat\b`), Exclude: regexp.MustCompile(`(?i)reader`), KEVVendor: "Adobe", KEVProduct: "acrobat"},
	{CPE: "7-zip:7-zip", Name: regexp.MustCompile(`(?i)^7-zip\b`), KEVVendor: "7-Zip"},
	{CPE: "rarlab:winrar", Name: regexp.MustCompile(`(?i)^winrar\b`), KEVVendor: "RARLAB"},
	{CPE: "notepad-plus-plus:notepad\\+\\+", Name: regexp.MustCompile(`(?i)^notepad\+\+`), KEVVendor: "Notepad++"},
	{CPE: "teamviewer:teamviewer", Name: regexp.MustCompile(`(?i)^teamviewer\b`), KEVVendor: "TeamViewer"},
	{CPE: "anydesk:anydesk", Name: regexp.MustCompile(`(?i)^anydesk\b`), KEVVendor: "AnyDesk"},
	{CPE: "simon_tatham:putty", Name: regexp.MustCompile(`(?i)^putty\b`), KEVVendor: "PuTTY"},
	{CPE: "videolan:vlc_media_player", Name: regexp.MustCompile(`(?i)^vlc media player\b`), KEVVendor: "VideoLAN"},
	{CPE: "winscp:winscp", Name: regexp.MustCompile(`(?i)^winscp\b`), KEVVendor: "WinSCP"},
	{CPE: "veeam:veeam_backup_\\&_replication", Name: regexp.MustCompile(`(?i)^veeam backup (&|and) replication\b`), KEVVendor: "Veeam"},
}

// CPEs renvoie les produits CPE d'un nom affiché.
func CPEs(name string) []string {
	n := strings.TrimSpace(name)
	var out []string
	for _, p := range Products {
		if p.Name.MatchString(n) && (p.Exclude == nil || !p.Exclude.MatchString(n)) {
			out = append(out, p.CPE)
		}
	}
	return out
}
