package env

import "testing"

func TestParseHosts(t *testing.T) {
	h := ParseHosts("# commentaire\n127.0.0.1 localhost\n10.0.0.5  erp.local erp # serveur\n\n")
	if len(h) != 2 || h[1].IP != "10.0.0.5" || len(h[1].Names) != 2 {
		t.Fatalf("%+v", h)
	}
}

func TestTLSAndUAC(t *testing.T) {
	if TLSState("", "", false, false) != "défaut OS" || TLSState("0", "", true, false) != "désactivé" || TLSState("1", "0", true, true) != "activé" {
		t.Fatal("tls")
	}
	if UACLevel("0", "5", "1") != "désactivé" || UACLevel("1", "2", "1") != "toujours notifier" {
		t.Fatal("uac")
	}
}
