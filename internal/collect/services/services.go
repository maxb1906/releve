// Package services relève les services Windows et pilotes noyau :
// état, type de démarrage, compte et binaire.
package services

import (
	"regexp"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève les services.
type Collector struct{}

func (Collector) Name() string                  { return "services" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 60 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

var perUserSuffix = regexp.MustCompile(`_[0-9a-fA-F]{4,8}$`)

// NormalizeName retire le suffixe aléatoire des services par utilisateur (OneSyncSvc_3a5f1).
func NormalizeName(name string, serviceType uint32) string {
	if serviceType&0x40 != 0 || serviceType&0x80 != 0 || perUserSuffix.MatchString(name) && serviceType&0x60 != 0 {
		return perUserSuffix.ReplaceAllString(name, "_*")
	}
	return name
}

// StartType traduit la valeur Start (et DelayedAutostart).
func StartType(start uint64, delayed bool) string {
	switch start {
	case 0:
		return "boot"
	case 1:
		return "système"
	case 2:
		if delayed {
			return "automatique (différé)"
		}
		return "automatique"
	case 3:
		return "manuel"
	case 4:
		return "désactivé"
	}
	return "inconnu"
}

// State traduit SERVICE_STATUS.CurrentState.
func State(s uint32) string {
	switch s {
	case 1:
		return "arrêté"
	case 2:
		return "démarrage"
	case 3:
		return "arrêt en cours"
	case 4:
		return "en cours"
	case 5:
		return "reprise"
	case 6:
		return "pause en cours"
	case 7:
		return "en pause"
	}
	return "inconnu"
}

// KindOf renvoie le type lisible.
func KindOf(t uint32) string {
	switch {
	case t&0x1 != 0:
		return "kernel-driver"
	case t&0x2 != 0:
		return "fs-driver"
	case t&0x40 != 0 || t&0x80 != 0:
		return "user-service"
	}
	return "service"
}

// ShortAccount normalise le compte de service.
func ShortAccount(a string) string {
	l := strings.ToLower(a)
	switch l {
	case "localsystem", ".\\localsystem", "":
		return "LocalSystem"
	case "nt authority\\localservice":
		return "LocalService"
	case "nt authority\\networkservice":
		return "NetworkService"
	}
	return a
}
