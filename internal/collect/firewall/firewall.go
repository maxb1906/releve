// Package firewall relève les profils actifs et les règles du pare-feu Windows (COM INetFwPolicy2).
package firewall

import (
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève le pare-feu.
type Collector struct{}

func (Collector) Name() string                  { return "firewall" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 90 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

// Profiles décode un masque NET_FW_PROFILE_TYPE2.
func Profiles(mask int) string {
	if mask == 0x7FFFFFFF || mask == 7 {
		return "tous"
	}
	var p []string
	if mask&1 != 0 {
		p = append(p, "domaine")
	}
	if mask&2 != 0 {
		p = append(p, "privé")
	}
	if mask&4 != 0 {
		p = append(p, "public")
	}
	return strings.Join(p, ",")
}

// Protocol décode un numéro de protocole IP.
func Protocol(p string) string {
	switch p {
	case "6":
		return "TCP"
	case "17":
		return "UDP"
	case "1":
		return "ICMPv4"
	case "58":
		return "ICMPv6"
	case "256", "":
		return "tous"
	}
	return p
}
