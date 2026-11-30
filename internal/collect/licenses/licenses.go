// Package licenses relève les licences Windows et Office : clé OEM en firmware
// (table ACPI MSDM), clé installée (DigitalProductId), canal et état d'activation.
// Les clés sont masquées (5 derniers caractères) sauf option IncludeKeys.
package licenses

import (
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève les licences.
type Collector struct{}

func (Collector) Name() string                  { return "licenses" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 90 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

const keyChars = "BCDFGHJKMPQRTVWXY2346789"

// DecodeProductKey décode une clé produit depuis DigitalProductId (Windows 8 et suivants,
// et format historique). Renvoie "" si les données sont trop courtes.
func DecodeProductKey(id []byte) string {
	const off = 52
	if len(id) < off+15 {
		return ""
	}
	b := make([]byte, 15)
	copy(b, id[off:off+15])
	isWin8 := (int(b[14]) / 6) & 1
	b[14] = b[14] & 0xF7
	out := make([]byte, 25)
	last := 0
	for i := 24; i >= 0; i-- {
		cur := 0
		for x := 14; x >= 0; x-- {
			cur = cur*256 + int(b[x])
			b[x] = byte(cur / 24)
			cur %= 24
		}
		out[i] = keyChars[cur]
		last = cur
	}
	key := string(out)
	if isWin8 == 1 {
		rest := key[1:]
		if last > len(rest) {
			last = len(rest)
		}
		key = rest[:last] + "N" + rest[last:]
	}
	if strings.Trim(key, "B") == "" {
		return ""
	}
	return FormatKey(key)
}

// FormatKey met une clé de 25 caractères au format XXXXX-XXXXX-...
func FormatKey(k string) string {
	k = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(k), "-", ""))
	if len(k) != 25 {
		return k
	}
	return k[0:5] + "-" + k[5:10] + "-" + k[10:15] + "-" + k[15:20] + "-" + k[20:25]
}

// MaskKey ne conserve que les 5 derniers caractères.
func MaskKey(k string) string {
	k = strings.ReplaceAll(strings.TrimSpace(k), "-", "")
	if len(k) < 5 {
		return ""
	}
	return "XXXXX-XXXXX-XXXXX-XXXXX-" + strings.ToUpper(k[len(k)-5:])
}

// MaskPartial construit la clé masquée à partir des 5 derniers caractères seuls.
func MaskPartial(last5 string) string {
	if len(last5) != 5 {
		return ""
	}
	return "XXXXX-XXXXX-XXXXX-XXXXX-" + strings.ToUpper(last5)
}

// ParseMSDM extrait la clé OEM d'une table ACPI MSDM.
func ParseMSDM(t []byte) string {
	if len(t) < 56+29 || string(t[0:4]) != "MSDM" {
		return ""
	}
	k := strings.TrimRight(string(t[56:56+29]), "\x00 ")
	if len(k) != 29 {
		return ""
	}
	return k
}

// LicenseStatus traduit SoftwareLicensingProduct.LicenseStatus.
func LicenseStatus(s string) string {
	switch s {
	case "0":
		return "Sans licence"
	case "1":
		return "Activé"
	case "2":
		return "Période de grâce initiale"
	case "3":
		return "Période de grâce (hors tolérance)"
	case "4":
		return "Période de grâce (non authentique)"
	case "5":
		return "Notification (non activé)"
	case "6":
		return "Période de grâce étendue"
	}
	return s
}

// Channel normalise le canal de licence (ProductKeyChannel ou Description).
func Channel(productKeyChannel, description string) string {
	c := strings.ToUpper(productKeyChannel + " " + description)
	switch {
	case strings.Contains(c, "GVLK") || strings.Contains(c, "KMSCLIENT"):
		return "Volume:GVLK"
	case strings.Contains(c, "MAK"):
		return "Volume:MAK"
	case strings.Contains(c, "KMS_"), strings.Contains(c, "VOLUME:KMS"):
		return "Volume:KMS host"
	case strings.Contains(c, "OEM"):
		return "OEM"
	case strings.Contains(c, "RETAIL"):
		return "Retail"
	case strings.Contains(c, "TIMEBASED_SUB") || strings.Contains(c, "SUBSCRIPTION"):
		return "Abonnement"
	case strings.Contains(c, "VOLUME"):
		return "Volume"
	}
	return strings.TrimSpace(productKeyChannel)
}

// Application IDs de SoftwareLicensingProduct.
const (
	AppWindows = "55c92734-d682-4d71-983e-d6ec3f16059f"
	AppOffice  = "0ff1ce15-a989-479d-af46-f275c6370663"
)
