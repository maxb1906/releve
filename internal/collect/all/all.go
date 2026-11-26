// Package all assemble la liste des collecteurs de Relevé.
package all

import (
	"releve/internal/collect"
	"releve/internal/collect/certs"
	"releve/internal/collect/dlls"
	"releve/internal/collect/drivers"
	"releve/internal/collect/env"
	"releve/internal/collect/firewall"
	"releve/internal/collect/licenses"
	"releve/internal/collect/runtimes"
	"releve/internal/collect/services"
	"releve/internal/collect/software"
	"releve/internal/focus"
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
