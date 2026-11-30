//go:build !windows

package runtimes

import (
	"context"

	"github.com/maxb1906/releve/internal/collect"
)

func (c Collector) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
func (c DataAccess) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
