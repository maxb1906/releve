// Package winutil regroupe les accès Windows en lecture seule partagés par les
// collecteurs : registre, WMI, signatures, chemins. Hors Windows, seules les
// fonctions portables de ce fichier sont disponibles.
package winutil

import (
	"regexp"
	"strings"
)

// NormPath normalise un chemin Windows pour comparaison (minuscules, \ final retiré, guillemets ôtés).
func NormPath(p string) string {
	p = strings.TrimSpace(strings.Trim(strings.TrimSpace(p), `"`))
	p = strings.ReplaceAll(p, "/", `\`)
	for len(p) > 3 && strings.HasSuffix(p, `\`) {
		p = p[:len(p)-1]
	}
	return strings.ToLower(p)
}

// JoinWin assemble des segments de chemin Windows.
func JoinWin(parts ...string) string {
	var b strings.Builder
	for i, p := range parts {
		if p == "" {
			continue
		}
		if i > 0 && b.Len() > 0 && !strings.HasSuffix(b.String(), `\`) {
			b.WriteByte('\\')
		}
		if i > 0 {
			p = strings.TrimLeft(p, `\`)
		}
		b.WriteString(p)
	}
	return b.String()
}

// DirWin renvoie le dossier parent d'un chemin Windows.
func DirWin(p string) string {
	i := strings.LastIndexAny(p, `\/`)
	if i < 0 {
		return ""
	}
	if i == 2 && len(p) > 1 && p[1] == ':' {
		return p[:3]
	}
	return p[:i]
}

// BaseWin renvoie le nom de fichier d'un chemin Windows.
func BaseWin(p string) string {
	i := strings.LastIndexAny(p, `\/`)
	return p[i+1:]
}

var imagePathRe = regexp.MustCompile(`(?i)^\s*"?([^"]+?\.(exe|dll|sys|com|ocx|cpl))"?(\s|$)`)

// ExePathFromCommand extrait le chemin d'exécutable d'une ligne de commande
// (ImagePath de service, UninstallString...).
func ExePathFromCommand(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	if strings.HasPrefix(cmd, `"`) {
		if j := strings.Index(cmd[1:], `"`); j >= 0 {
			return cmd[1 : j+1]
		}
	}
	if m := imagePathRe.FindStringSubmatch(cmd); m != nil {
		return m[1]
	}
	if i := strings.IndexByte(cmd, ' '); i > 0 {
		return cmd[:i]
	}
	return cmd
}

// FixNTPath convertit les chemins de type \SystemRoot\ ou \??\ en chemins Win32.
func FixNTPath(p, systemRoot string) string {
	lp := strings.ToLower(p)
	switch {
	case strings.HasPrefix(lp, `\systemroot\`):
		return systemRoot + p[len(`\SystemRoot`):]
	case strings.HasPrefix(lp, `system32\`):
		return systemRoot + `\` + p
	case strings.HasPrefix(lp, `\??\`):
		return p[4:]
	}
	return p
}

// ParseWinHTTPSettings décode la valeur binaire WinHttpSettings.
func ParseWinHTTPSettings(b []byte) (proxy, bypass string, direct bool) {
	if len(b) < 12 {
		return "", "", true
	}
	le := func(o int) int {
		if o+4 > len(b) {
			return 0
		}
		return int(uint32(b[o]) | uint32(b[o+1])<<8 | uint32(b[o+2])<<16 | uint32(b[o+3])<<24)
	}
	flags := le(8)
	off := 12
	n := le(off)
	off += 4
	if n > 0 && off+n <= len(b) {
		proxy = string(b[off : off+n])
	}
	off += n
	n = le(off)
	off += 4
	if n > 0 && off+n <= len(b) {
		bypass = string(b[off : off+n])
	}
	return proxy, bypass, flags&2 == 0 && proxy == ""
}
