//go:build !windows

package firewall

import (
	"context"

	"releve/internal/collect"
)

func (c Collector) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
