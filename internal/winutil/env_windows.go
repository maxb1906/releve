//go:build windows

package winutil

import (
	"os"
	"strings"

	"github.com/maxb1906/releve/internal/pefile"
)

const sysEnvPath = `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`

// SystemEnv renvoie les variables d'environnement système (valeurs brutes).
func SystemEnv() map[string]string {
	k, err := Open(HKLM, sysEnvPath, 0)
	if err != nil {
		return nil
	}
	defer k.Close()
	return k.Values()
}

// UserEnv renvoie les variables d'environnement de l'utilisateur courant (valeurs brutes).
func UserEnv() map[string]string {
	k, err := Open(HKCU, `Environment`, 0)
	if err != nil {
		return nil
	}
	defer k.Close()
	return k.Values()
}

func getCI(m map[string]string, name string) string {
	for k, v := range m {
		if strings.EqualFold(k, name) {
			return v
		}
	}
	return ""
}

// SplitPath découpe une variable PATH en entrées non vides.
func SplitPath(p string) []string {
	var out []string
	for _, e := range strings.Split(p, ";") {
		if e = strings.TrimSpace(e); e != "" {
			out = append(out, e)
		}
	}
	return out
}

// EffectivePath renvoie le PATH qu'obtient un nouveau processus : système puis utilisateur, développés.
func EffectivePath() []string {
	var out []string
	for _, e := range SplitPath(getCI(SystemEnv(), "Path")) {
		out = append(out, Expand(e))
	}
	for _, e := range SplitPath(getCI(UserEnv(), "Path")) {
		out = append(out, Expand(e))
	}
	if len(out) == 0 {
		out = SplitPath(os.Getenv("PATH"))
	}
	return out
}

// FindInPath renvoie toutes les occurrences d'un exécutable dans le PATH, dans l'ordre.
func FindInPath(exe string) []string {
	var out []string
	seen := map[string]bool{}
	for _, d := range EffectivePath() {
		p := JoinWin(d, exe)
		if seen[NormPath(p)] {
			continue
		}
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			seen[NormPath(p)] = true
			out = append(out, p)
		}
	}
	return out
}

// FileVersion lit la version de fichier d'un PE (vide si absente).
func FileVersion(path string) string {
	info, err := pefile.Open(path)
	if err != nil {
		return ""
	}
	return info.Version
}

// Exists indique si un chemin existe.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
