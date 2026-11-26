//go:build !windows

package focus

import "releve/internal/collect"

// LocalEnv n'est disponible que sous Windows.
func LocalEnv() (Env, error) { return Env{}, collect.ErrUnsupported }
