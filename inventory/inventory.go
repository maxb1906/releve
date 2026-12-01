// Package inventory est l'interface publique de la collecte de Relevé, pour
// les autres outils des suites (réorganisation : un seul inventaire) :
// Équerre y lit les logiciels installés, Presse les pilotes d'impression.
// Lecture seule, aucun accès réseau ; hors Windows, listes vides.
package inventory

import (
	"context"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/collect/drivers"
	"github.com/maxb1906/releve/internal/collect/software"
)

// Software est un logiciel installé.
type Software struct {
	Name      string `json:"name"`
	Version   string `json:"version,omitempty"`
	Publisher string `json:"publisher,omitempty"`
	Kind      string `json:"kind"`             // msi, exe, appx…
	Scope     string `json:"scope,omitempty"`  // machine, user…
	Hidden    bool   `json:"hidden,omitempty"` // composant système (absent de « Applications »)
}

// Driver est un pilote de périphérique (Win32_PnPSignedDriver, ou registre).
type Driver struct {
	Class        string `json:"class"`
	Name         string `json:"name"`
	Version      string `json:"version,omitempty"`
	Date         string `json:"date,omitempty"`
	Provider     string `json:"provider,omitempty"`
	Signed       string `json:"signed,omitempty"` // "true", "false" ou "" (inconnu)
	Signer       string `json:"signer,omitempty"`
	INF          string `json:"inf,omitempty"`
	Manufacturer string `json:"manufacturer,omitempty"`
	HardwareID   string `json:"hardware_id,omitempty"`
	Instances    int    `json:"instances"`
}

func run(ctx context.Context, c collect.Collector, timeout time.Duration) ([]collect.Entity, []string) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ents, warns := c.Collect(ctx, &collect.Options{})
	var w []string
	for _, x := range warns {
		w = append(w, x.Message)
	}
	return ents, w
}

// InstalledSoftware renvoie les logiciels installés (entrées de
// désinstallation fusionnées avec l'API Windows Installer, puis paquets
// Appx de l'utilisateur), et les avertissements de collecte.
func InstalledSoftware(ctx context.Context) ([]Software, []string) {
	var out []Software
	var warns []string
	for _, c := range []collect.Collector{software.Installed{}, software.Appx{}} {
		ents, w := run(ctx, c, 60*time.Second)
		warns = append(warns, w...)
		for _, e := range ents {
			out = append(out, Software{Name: e.Name, Version: e.Version, Publisher: e.Publisher, Kind: e.Kind,
				Scope: e.Attr("scope"), Hidden: e.Attr("hidden") == "true"})
		}
	}
	return out, warns
}

// Drivers renvoie les pilotes de la classe donnée (ex. « PRINTER »,
// insensible à la casse ; vide : toutes les classes).
func Drivers(ctx context.Context, class string) ([]Driver, []string) {
	ents, warns := run(ctx, drivers.Collector{}, 120*time.Second)
	var out []Driver
	for _, e := range ents {
		d := Driver{Class: e.Attr("class"), Name: e.Name, Version: e.Version, Date: e.Attr("date"), Provider: e.Publisher,
			Signed: strings.ToLower(e.Attr("signed")), Signer: e.Attr("signer"), INF: e.Attr("inf"), Manufacturer: e.Attr("manufacturer"),
			HardwareID: e.Attr("hardware_id"), Instances: 1}
		if n := e.Attr("instances"); n != "" {
			d.Instances = atoi(n)
		}
		if class == "" || strings.EqualFold(d.Class, class) {
			out = append(out, d)
		}
	}
	return out, warns
}

func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int(r-'0')
	}
	return n
}
