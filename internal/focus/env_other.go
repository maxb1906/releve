//go:build !windows

package focus

import "github.com/maxb1906/releve/internal/collect"

// LocalEnv n'est disponible que sous Windows.
func LocalEnv() (Env, error) { return Env{}, collect.ErrUnsupported }
