package services

import "testing"

func TestNormalize(t *testing.T) {
	if NormalizeName("OneSyncSvc_3a5f1", 0xE0) != "OneSyncSvc_*" || NormalizeName("Spooler", 0x110) != "Spooler" {
		t.Fatal("normalisation")
	}
	if StartType(2, true) != "automatique (différé)" || KindOf(1) != "kernel-driver" || ShortAccount("") != "LocalSystem" {
		t.Fatal("traductions")
	}
}
