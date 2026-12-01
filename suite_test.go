package main

import (
	"testing"

	"github.com/maxb1906/socle/v2/suite/conformance"
)

// TestSuiteConformance vérifie « releve suite » avec le kit de la suite (sous
// Linux, les collecteurs Windows sont « unsupported » : le relevé est vide
// mais le contrat doit être respecté ; la CI Windows fait le relevé réel).
func TestSuiteConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("compile l'exe")
	}
	exe := conformance.Build(t, ".", "")
	r := conformance.Test(t, conformance.Options{Command: []string{exe}, Tool: "releve"})
	if len(r.Results) != 1 || len(r.Results[0].Artifacts) != 2 {
		t.Fatalf("résultat : %+v", r.Results)
	}
}
