//go:build windows

package env

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

type acc struct{ out []collect.Entity }

func (a *acc) add(kind, name, value string, key []string, attrs map[string]string) {
	for k, v := range attrs {
		if v == "" {
			delete(attrs, k)
		}
	}
	a.out = append(a.out, collect.Entity{
		Key: snapshot.MakeKey(append([]string{snapshot.CatEnv, kind}, key...)...), Category: snapshot.CatEnv,
		Kind: kind, Name: name, Version: value, Attrs: attrs,
	})
}

func (Collector) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	a := &acc{}
	var warns []collect.Warning
	profile := os.Getenv("USERPROFILE")
	envVars(a, profile)
	regional(a)
	tls(a)
	proxy(a)
	hosts(a, &warns)
	drives(a)
	security(a)
	if ctx.Err() == nil {
		fonts(a)
	}
	return a.out, warns
}

// ---- Variables et PATH ----

func envVars(a *acc, profile string) {
	for _, scope := range []struct {
		name string
		vars map[string]string
	}{{"system", winutil.SystemEnv()}, {"user", winutil.UserEnv()}} {
		for name, raw := range scope.vars {
			ln := strings.ToLower(name)
			attrs := map[string]string{"scope": scope.name, "expanded": normProfile(winutil.Expand(raw), profile)}
			if VolatileVars[ln] {
				attrs["volatile"] = "true"
			}
			a.add("var", name, normProfile(raw, profile), []string{scope.name, name}, attrs)
			if ln == "path" {
				pathEntries(a, scope.name, raw, profile)
			}
		}
	}
	// PATH effectif (ordre complet d'un nouveau processus).
	eff := winutil.EffectivePath()
	norm := make([]string, len(eff))
	for i, e := range eff {
		norm[i] = normProfile(e, profile)
	}
	a.add("path-effective", "PATH effectif", strings.Join(norm, ";"), []string{"effective"}, map[string]string{"entries": strconv.Itoa(len(eff))})
}

func pathEntries(a *acc, scope, raw, profile string) {
	seen := map[string]int{}
	for i, e := range winutil.SplitPath(raw) {
		exp := winutil.Expand(e)
		n := winutil.NormPath(exp)
		attrs := map[string]string{"scope": scope, "position": strconv.Itoa(i + 1), "raw": e, "expanded": exp}
		st, err := os.Stat(exp)
		switch {
		case err != nil:
			attrs["exists"] = "false"
		case !st.IsDir():
			attrs["exists"] = "false"
			attrs["not_a_dir"] = "true"
		default:
			attrs["exists"] = "true"
		}
		if first, dup := seen[n]; dup {
			attrs["duplicate_of"] = strconv.Itoa(first)
		} else {
			seen[n] = i + 1
		}
		if strings.HasPrefix(exp, `"`) || strings.HasSuffix(exp, `"`) {
			attrs["quoted"] = "true"
		}
		key := normProfile(n, profile)
		if _, dup := attrs["duplicate_of"]; dup {
			key += "#" + strconv.Itoa(i+1)
		}
		a.add("path", e, "", []string{scope, key}, attrs)
	}
}

func normProfile(s, profile string) string {
	if profile == "" {
		return s
	}
	if i := strings.Index(strings.ToLower(s), strings.ToLower(profile)); i >= 0 {
		return s[:i] + "%USERPROFILE%" + s[i+len(profile):]
	}
	return s
}

// ---- Régional, pages de code, fuseau ----

func regional(a *acc) {
	if k, err := winutil.Open(winutil.HKCU, `Control Panel\International`, 0); err == nil {
		labels := map[string]string{
			"sDecimal": "Séparateur décimal", "sThousand": "Séparateur de milliers", "sList": "Séparateur de liste",
			"sShortDate": "Format de date court", "sLongDate": "Format de date long", "sTimeFormat": "Format d'heure",
			"sShortTime": "Format d'heure court", "LocaleName": "Locale utilisateur", "sCurrency": "Symbole monétaire",
			"sMonDecimalSep": "Séparateur décimal monétaire", "iMeasure": "Système de mesure", "iFirstDayOfWeek": "Premier jour de la semaine",
			"sNativeDigits": "Chiffres", "iNegNumber": "Format des nombres négatifs", "sDate": "Séparateur de date", "sTime": "Séparateur d'heure",
			"iCountry": "Pays", "sCountry": "Pays (nom)",
		}
		for name, label := range labels {
			if v, ok := k.Get(name); ok {
				a.add("regional", label, quoteVisible(v), []string{name}, map[string]string{"value_name": name})
			}
		}
		k.Close()
	}
	a.add("regional", "Locale utilisateur effective", winutil.UserLocaleName(), []string{"effective-locale"}, nil)
	if k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Nls\CodePage`, 0); err == nil {
		acp, oem, mac := k.String("ACP"), k.String("OEMCP"), k.String("MACCP")
		a.add("codepage", "Page de code ANSI (ACP)", acp, []string{"acp"}, nil)
		a.add("codepage", "Page de code OEM", oem, []string{"oemcp"}, nil)
		a.add("codepage", "Page de code Mac", mac, []string{"maccp"}, nil)
		utf8 := "non"
		if acp == "65001" {
			utf8 = "oui"
		}
		a.add("codepage", "Bêta : UTF-8 pour la prise en charge mondiale", utf8, []string{"utf8-beta"}, nil)
		k.Close()
	}
	a.add("codepage", "ACP effective du processus", strconv.FormatUint(uint64(winutil.ACP()), 10), []string{"acp-effective"}, nil)
	if k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Nls\Language`, 0); err == nil {
		a.add("regional", "Langue système (défaut)", k.String("Default"), []string{"system-language"}, nil)
		a.add("regional", "Langue d'installation", k.String("InstallLanguage"), []string{"install-language"}, nil)
		k.Close()
	}
	if k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\TimeZoneInformation`, 0); err == nil {
		a.add("timezone", "Fuseau horaire", k.String("TimeZoneKeyName"), []string{"timezone"}, map[string]string{
			"dynamic_dst_disabled": k.String("DynamicDaylightTimeDisabled"), "bias": k.String("Bias"),
			"real_time_is_universal": k.String("RealTimeIsUniversal"),
		})
		k.Close()
	}
}

// quoteVisible rend visibles les espaces (séparateur de milliers insécable, etc.).
func quoteVisible(v string) string {
	if v == "" {
		return "(vide)"
	}
	if strings.TrimSpace(v) == "" || strings.ContainsAny(v, "  ") {
		r := strings.NewReplacer(" ", "␠", " ", "⍽(NBSP)", " ", "⍽(NNBSP)")
		return r.Replace(v)
	}
	return v
}

// ---- TLS ----

func tls(a *acc) {
	const base = `SYSTEM\CurrentControlSet\Control\SecurityProviders\SCHANNEL\Protocols`
	for _, proto := range []string{"SSL 2.0", "SSL 3.0", "TLS 1.0", "TLS 1.1", "TLS 1.2", "TLS 1.3", "DTLS 1.0", "DTLS 1.2"} {
		for _, side := range []string{"Client", "Server"} {
			en, hasEn := winutil.ReadValue(winutil.HKLM, base+`\`+proto+`\`+side, "Enabled", 0)
			dbd, hasDBD := winutil.ReadValue(winutil.HKLM, base+`\`+proto+`\`+side, "DisabledByDefault", 0)
			if en == "4294967295" {
				en = "1"
			}
			state := TLSState(en, dbd, hasEn, hasDBD)
			a.add("tls", "SCHANNEL "+proto+" ("+strings.ToLower(side)+")", state, []string{proto, side}, map[string]string{"enabled": en, "disabled_by_default": dbd})
		}
	}
	for _, v := range winutil.Views {
		for _, fw := range []string{`v4.0.30319`, `v2.0.50727`} {
			k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\.NETFramework\`+fw, v.Flag)
			if err != nil {
				continue
			}
			for _, name := range []string{"SchUseStrongCrypto", "SystemDefaultTlsVersions"} {
				val, ok := k.Get(name)
				if !ok {
					val = "absent"
				}
				a.add("tls-dotnet", ".NET "+fw+" "+name+" ("+v.Arch+")", val, []string{fw, v.Arch, name}, nil)
			}
			k.Close()
		}
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\SecurityProviders\SCHANNEL\KeyExchangeAlgorithms\Diffie-Hellman`, "ServerMinKeyBitLength", 0); ok {
		a.add("tls", "SCHANNEL DH taille minimale", v, []string{"dh-min"}, nil)
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SOFTWARE\Policies\Microsoft\Cryptography\Configuration\SSL\00010002`, "Functions", 0); ok {
		a.add("tls", "Ordre des suites (stratégie)", v, []string{"cipher-order"}, nil)
	}
}

// ---- Proxy ----

func proxy(a *acc) {
	const is = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	if k, err := winutil.Open(winutil.HKCU, is, 0); err == nil {
		en := k.String("ProxyEnable")
		a.add("proxy", "WinINET : proxy activé", map[string]string{"1": "oui", "0": "non", "": "non"}[en], []string{"wininet", "enable"}, nil)
		a.add("proxy", "WinINET : serveur", k.String("ProxyServer"), []string{"wininet", "server"}, nil)
		a.add("proxy", "WinINET : exceptions", k.String("ProxyOverride"), []string{"wininet", "override"}, nil)
		a.add("proxy", "WinINET : script PAC", k.String("AutoConfigURL"), []string{"wininet", "pac"}, nil)
		k.Close()
	}
	if b := func() []byte {
		k, err := winutil.Open(winutil.HKCU, is+`\Connections`, 0)
		if err != nil {
			return nil
		}
		defer k.Close()
		return k.Binary("DefaultConnectionSettings")
	}(); len(b) > 8 {
		auto := "non"
		if b[8]&0x08 != 0 {
			auto = "oui"
		}
		a.add("proxy", "WinINET : détection automatique (WPAD)", auto, []string{"wininet", "wpad"}, nil)
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `Software\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`, "ProxySettingsPerUser", 0); ok {
		a.add("proxy", "Proxy par utilisateur (stratégie)", v, []string{"policy", "per-user"}, nil)
	}
	k, err := winutil.Open(winutil.HKLM, is+`\Connections`, winutil.View64)
	if err == nil {
		b := k.Binary("WinHttpSettings")
		k.Close()
		p, by, direct := winutil.ParseWinHTTPSettings(b)
		mode := "proxy"
		if direct || b == nil {
			mode = "accès direct"
		}
		a.add("proxy", "WinHTTP : mode", mode, []string{"winhttp", "mode"}, nil)
		if p != "" {
			a.add("proxy", "WinHTTP : serveur", p, []string{"winhttp", "server"}, nil)
			a.add("proxy", "WinHTTP : exceptions", by, []string{"winhttp", "bypass"}, nil)
		}
	}
}

// ---- hosts ----

func hosts(a *acc, warns *[]collect.Warning) {
	p := filepath.Join(winutil.System32(), "drivers", "etc", "hosts")
	b, err := os.ReadFile(p)
	if err != nil {
		*warns = append(*warns, collect.Warning{Level: "info", Message: "fichier hosts illisible : " + err.Error()})
		return
	}
	sum := sha256.Sum256(b)
	entries := ParseHosts(string(b))
	a.add("hosts-file", "Fichier hosts", strconv.Itoa(len(entries))+" entrée(s) active(s)", []string{"file"}, map[string]string{"sha256": hex.EncodeToString(sum[:]), "path": p})
	for _, e := range entries {
		for _, n := range e.Names {
			a.add("hosts", n, e.IP, []string{strings.ToLower(n)}, nil)
		}
	}
}

// ---- Lecteurs ----

func drives(a *acc) {
	if k, err := winutil.Open(winutil.HKCU, `Network`, 0); err == nil {
		for _, l := range k.SubKeys() {
			if s, err := k.Sub(l); err == nil {
				a.add("mapped-drive", strings.ToUpper(l)+":", s.String("RemotePath"), []string{strings.ToLower(l)}, map[string]string{"persistent": "true", "provider": s.String("ProviderName")})
				s.Close()
			}
		}
		k.Close()
	}
	for root, t := range winutil.Drives() {
		if t == "network" {
			a.add("drive", root, t, []string{strings.ToLower(root)}, nil)
		}
	}
}

// ---- Sécurité : UAC, DEP ----

func security(a *acc) {
	if k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System`, 0); err == nil {
		lua, consent, sd := k.String("EnableLUA"), k.String("ConsentPromptBehaviorAdmin"), k.String("PromptOnSecureDesktop")
		a.add("uac", "Niveau UAC", UACLevel(lua, consent, sd), []string{"level"}, map[string]string{"EnableLUA": lua, "ConsentPromptBehaviorAdmin": consent, "PromptOnSecureDesktop": sd,
			"FilterAdministratorToken": k.String("FilterAdministratorToken"), "LocalAccountTokenFilterPolicy": k.String("LocalAccountTokenFilterPolicy")})
		k.Close()
	}
	a.add("dep", "Stratégie DEP", winutil.DEPPolicy(), []string{"policy"}, nil)
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\FileSystem`, "LongPathsEnabled", 0); ok {
		a.add("filesystem", "Chemins longs (> 260)", map[string]string{"1": "activés", "0": "désactivés"}[v], []string{"longpaths"}, nil)
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\FileSystem`, "NtfsDisable8dot3NameCreation", 0); ok {
		a.add("filesystem", "Noms courts 8.3", v, []string{"8dot3"}, nil)
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Session Manager`, "SafeDllSearchMode", 0); ok {
		a.add("dllsearch", "SafeDllSearchMode", v, []string{"safedllsearchmode"}, nil)
	} else {
		a.add("dllsearch", "SafeDllSearchMode", "défaut (1)", []string{"safedllsearchmode"}, nil)
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Session Manager`, "CWDIllegalInDllSearch", 0); ok {
		a.add("dllsearch", "CWDIllegalInDllSearch", v, []string{"cwdillegal"}, nil)
	}
}

// ---- Polices ----

func fonts(a *acc) {
	for _, root := range []struct {
		k     registry.Key
		scope string
	}{{winutil.HKLM, "machine"}, {winutil.HKCU, "user"}} {
		k, err := winutil.Open(root.k, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Fonts`, 0)
		if err != nil {
			continue
		}
		for name, file := range k.Values() {
			a.add("font", name, "", []string{root.scope, name}, map[string]string{"file": file, "scope": root.scope})
		}
		k.Close()
	}
}
