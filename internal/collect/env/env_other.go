//go:build !windows

package env

import (
	"context"

	"releve/internal/collect"
)

func (c Collector) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
