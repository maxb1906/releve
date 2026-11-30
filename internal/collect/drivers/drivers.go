// Package drivers relève les pilotes de périphériques : version, date, fournisseur, signature.
package drivers

import (
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève les pilotes.
type Collector struct{}

func (Collector) Name() string                  { return "drivers" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 120 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

// CIMDate convertit une date CIM (20230115000000.000000-000) ou M-D-YYYY en AAAA-MM-JJ.
func CIMDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 8 && s[0] >= '0' && s[0] <= '9' && !strings.Contains(s[:8], "-") && !strings.Contains(s[:8], "/") {
		return s[0:4] + "-" + s[4:6] + "-" + s[6:8]
	}
	for _, layout := range []string{"1-2-2006", "01-02-2006", "1/2/2006", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return s
}
