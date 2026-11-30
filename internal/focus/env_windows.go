//go:build windows

package focus

import (
	"strings"

	"github.com/maxb1906/releve/internal/winutil"
)

// LocalEnv décrit la machine courante pour la simulation.
func LocalEnv() (Env, error) {
	env := Env{SystemRoot: winutil.SystemRoot(), OSArch: winutil.NativeArch(), KnownDLLs: map[string]bool{}, SafeDllSearchMode: true}
	if k, err := winutil.Open(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Session Manager\KnownDLLs`, 0); err == nil {
		for _, v := range k.Values() {
			env.KnownDLLs[strings.ToLower(v)] = true
		}
		k.Close()
	}
	if v, ok := winutil.ReadValue(winutil.HKLM, `SYSTEM\CurrentControlSet\Control\Session Manager`, "SafeDllSearchMode", 0); ok && v == "0" {
		env.SafeDllSearchMode = false
	}
	env.Path = winutil.EffectivePath()
	return env, nil
}
