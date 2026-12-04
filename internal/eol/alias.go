package eol

import (
	"regexp"
	"strings"
)

// alias relie un nom affiché (programmes installés) à un produit
// endoflife.date. Un logiciel non reconnu reste « inconnu » : jamais
// « supporté ».
type alias struct {
	re      *regexp.Regexp
	product string
	exclude *regexp.Regexp
}

var aliases = []alias{
	{re: regexp.MustCompile(`(?i)^mozilla firefox\b`), product: "firefox"},
	{re: regexp.MustCompile(`(?i)^google chrome$`), product: "chrome"},
	{re: regexp.MustCompile(`(?i)^php\b`), product: "php"},
	{re: regexp.MustCompile(`(?i)^postgresql\s+\d`), product: "postgresql"},
	{re: regexp.MustCompile(`(?i)^mysql server\b`), product: "mysql"},
	{re: regexp.MustCompile(`(?i)^mariadb\b`), product: "mariadb"},
	{re: regexp.MustCompile(`(?i)^oracle vm virtualbox\b|^oracle virtualbox\b`), product: "virtualbox"},
	{re: regexp.MustCompile(`(?i)^veeam backup (&|and) replication\b`), product: "veeam-backup-and-replication"},
	{re: regexp.MustCompile(`(?i)^notepad\+\+`), product: "notepad-plus-plus"},
	{re: regexp.MustCompile(`(?i)^apache tomcat\b`), product: "tomcat", exclude: regexp.MustCompile(`(?i)connector`)},
	{re: regexp.MustCompile(`(?i)^libreoffice\b`), product: "libreoffice", exclude: regexp.MustCompile(`(?i)help pack|language pack`)},
}

// Software renvoie le produit endoflife.date d'un programme installé
// (nom affiché), ou "" s'il n'est pas reconnu.
func Software(name string) string {
	n := strings.TrimSpace(name)
	for _, a := range aliases {
		if a.re.MatchString(n) && (a.exclude == nil || !a.exclude.MatchString(n)) {
			return a.product
		}
	}
	return ""
}
