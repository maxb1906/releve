// Package env relève l'environnement, matière première du diff : variables,
// PATH découpé, paramètres régionaux, pages de code, fuseau, TLS, proxy,
// fichier hosts, lecteurs réseau, UAC, DEP et polices.
package env

import (
	"strings"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève l'environnement.
type Collector struct{}

func (Collector) Name() string     { return "env" }
func (Collector) NeedsAdmin() bool { return false }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

// VolatileVars sont des variables propres à la session ou à la machine, écartées du diff.
var VolatileVars = map[string]bool{
	"temp": true, "tmp": true, "sessionname": true, "logonserver": true, "clientname": true,
	"computername": true, "userdomain": true, "userdomain_roamingprofile": true, "username": true,
	"userprofile": true, "homepath": true, "homedrive": true, "homeshare": true, "appdata": true,
	"localappdata": true, "onedrive": true, "onedriveconsumer": true, "onedrivecommercial": true,
	"processor_identifier": true, "processor_level": true, "processor_revision": true, "number_of_processors": true,
}

// HostsEntry est une ligne active du fichier hosts.
type HostsEntry struct {
	IP    string
	Names []string
}

// ParseHosts lit le contenu d'un fichier hosts.
func ParseHosts(content string) []HostsEntry {
	var out []HostsEntry
	for _, line := range strings.Split(content, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		out = append(out, HostsEntry{IP: f[0], Names: f[1:]})
	}
	return out
}

// TLSState résume un protocole SCHANNEL côté client ou serveur.
func TLSState(enabled, disabledByDefault string, hasEnabled, hasDBD bool) string {
	switch {
	case !hasEnabled && !hasDBD:
		return "défaut OS"
	case hasEnabled && enabled == "0":
		return "désactivé"
	case hasDBD && disabledByDefault == "1":
		return "désactivé par défaut"
	case hasEnabled:
		return "activé"
	}
	return "défaut OS"
}

// UACLevel résume le niveau UAC à partir des valeurs de stratégie.
func UACLevel(enableLUA, consent, secureDesktop string) string {
	if enableLUA == "0" {
		return "désactivé"
	}
	switch consent {
	case "0":
		return "élever sans demander"
	case "1", "3":
		return "demander les identifiants"
	case "2":
		return "toujours notifier"
	case "5":
		if secureDesktop == "0" {
			return "notifier (sans bureau sécurisé)"
		}
		return "notifier (défaut)"
	case "4":
		return "demander le consentement"
	}
	return "inconnu"
}
