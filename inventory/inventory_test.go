package inventory

import (
	"context"
	"runtime"
	"testing"
)

// Hors Windows, la collecte renvoie des listes vides sans erreur bloquante ;
// sous Windows (CI), au moins un logiciel est installé.
func TestInventory(t *testing.T) {
	sw, _ := InstalledSoftware(context.Background())
	if runtime.GOOS == "windows" && len(sw) == 0 {
		t.Error("aucun logiciel installé trouvé")
	}
	if _, w := Drivers(context.Background(), "PRINTER"); runtime.GOOS != "windows" && len(w) > 1 {
		t.Log(w)
	}
	if atoi("12x") != 12 {
		t.Error("atoi")
	}
}
