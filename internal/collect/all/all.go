// Package all assemble la liste des collecteurs de Relevé.
package all

import (
	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/collect/certs"
	"github.com/maxb1906/releve/internal/collect/dlls"
	"github.com/maxb1906/releve/internal/collect/drivers"
	"github.com/maxb1906/releve/internal/collect/env"
	"github.com/maxb1906/releve/internal/collect/firewall"
	"github.com/maxb1906/releve/internal/collect/licenses"
	"github.com/maxb1906/releve/internal/collect/runtimes"
	"github.com/maxb1906/releve/internal/collect/services"
	"github.com/maxb1906/releve/internal/collect/software"
	"github.com/maxb1906/releve/internal/focus"
)

// Collectors renvoie tous les collecteurs disponibles.
func Collectors() []collect.Collector {
	var out []collect.Collector
	out = append(out, software.Collectors()...)
	out = append(out, runtimes.Collectors()...)
	out = append(out, certs.Collector{})
	out = append(out, licenses.Collectors()...)
	out = append(out, env.Collectors()...)
	out = append(out, dlls.Collectors()...)
	out = append(out, drivers.Collectors()...)
	out = append(out, firewall.Collectors()...)
	out = append(out, services.Collectors()...)
	out = append(out, focus.Collector{})
	return out
}

// Names liste les noms des collecteurs.
func Names() []string {
	var n []string
	for _, c := range Collectors() {
		n = append(n, c.Name())
	}
	return n
}
