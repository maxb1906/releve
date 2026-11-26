//go:build !windows

package runtimes

import (
	"context"

	"releve/internal/collect"
)

func (c Collector) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
func (c DataAccess) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
