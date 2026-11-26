// Package vers compare des numéros de version hétérogènes (1.8.0_392, 8.0.11, 17.0.9+9, 23.01...).
package vers

import (
	"strconv"
	"strings"
	"unicode"
)

// Parts découpe une version en segments numériques.
func Parts(v string) []int {
	var out []int
	cur, in := 0, false
	if i := strings.IndexByte(v, '+'); i > 0 {
		v = v[:i] // métadonnées de build (semver) ignorées
	}
	for _, r := range v {
		if unicode.IsDigit(r) {
			cur = cur*10 + int(r-'0')
			in = true
			if cur > 1<<40 {
				cur = 1 << 40
			}
			continue
		}
		if in {
			out = append(out, cur)
			cur, in = 0, false
		}
	}
	if in {
		out = append(out, cur)
	}
	return out
}

// Compare renvoie -1, 0 ou 1.
func Compare(a, b string) int {
	pa, pb := Parts(a), Parts(b)
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Major renvoie le premier segment (ou -1).
func Major(v string) int {
	p := Parts(v)
	if len(p) == 0 {
		return -1
	}
	return p[0]
}

// MajorMinor renvoie "X.Y".
func MajorMinor(v string) string {
	p := Parts(v)
	switch len(p) {
	case 0:
		return ""
	case 1:
		return strconv.Itoa(p[0])
	}
	return strconv.Itoa(p[0]) + "." + strconv.Itoa(p[1])
}

// JavaMajor renvoie la version majeure Java (1.8.0_392 → 8, 17.0.9 → 17).
func JavaMajor(v string) int {
	p := Parts(strings.TrimSpace(v))
	if len(p) == 0 {
		return -1
	}
	if p[0] == 1 && len(p) > 1 {
		return p[1]
	}
	return p[0]
}
