//go:build !windows

package licenses

import (
	"context"

	"github.com/maxb1906/releve/internal/collect"
)

func (c Collector) Collect(context.Context, *collect.Options) ([]collect.Entity, []collect.Warning) {
	return collect.Unsupported(c.Name())
}
