package software

import "testing"

func TestMerge(t *testing.T) {
	es := []UninstallEntry{
		{KeyName: "7-Zip", DisplayName: "7-Zip 23.01 (x64)", DisplayVersion: "23.01", Publisher: "Igor Pavlov", Scope: "machine", View: "x64"},
		{KeyName: "{23170F69-40C1-2702-2301-000001000000}", DisplayName: "7-Zip 23.01 (x64)", DisplayVersion: "23.01", Publisher: "Igor Pavlov", Scope: "machine", View: "x86"},
		{KeyName: "{90160000-008C-0000-0000-0000000FF1CE}", DisplayName: "Office 16 Click-to-Run Extensibility Component", DisplayVersion: "16.0.1", SystemComponent: true, Scope: "machine", View: "x64"},
		{KeyName: "vide"},
	}
	out := Merge(es, map[string]map[string]string{"{90160000-008C-0000-0000-0000000FF1CE}": {"language": "1036"}})
	if len(out) != 2 {
		t.Fatalf("attendu 2 entités, obtenu %d : %+v", len(out), out)
	}
	if out[0].Arch != "x64+x86" || out[0].Kind != "win32" {
		t.Fatalf("fusion : %+v", out[0])
	}
	if out[1].Kind != "msi" || out[1].Attrs["hidden"] != "true" || out[1].Attrs["msi_language"] != "1036" {
		t.Fatalf("msi : %+v", out[1])
	}
}

func TestSystemAppx(t *testing.T) {
	if !IsSystemAppx("Microsoft.VCLibs.140.00", false, "") || IsSystemAppx("SpotifyAB.SpotifyMusic", false, `C:\Program Files\WindowsApps\x`) {
		t.Fatal("classement AppX")
	}
}
