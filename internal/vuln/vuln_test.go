package vuln

import "testing"

func TestCPEs(t *testing.T) {
	cases := map[string]string{
		"Google Chrome":                      "google:chrome",
		"Mozilla Firefox (x64 fr)":           "mozilla:firefox",
		"Mozilla Firefox ESR (x64 fr)":       "mozilla:firefox_esr",
		"Adobe Acrobat Reader DC - Français": "adobe:acrobat_reader_dc",
		"Adobe Acrobat (64-bit)":             "adobe:acrobat_dc",
		"7-Zip 23.01 (x64)":                  "7-zip:7-zip",
		"WinRAR 6.02 (64 bits)":              "rarlab:winrar",
		"Veeam Backup & Replication":         "veeam:veeam_backup_\\&_replication",
		"Google Chrome Remote Desktop Host":  "",
		"Microsoft Edge":                     "",
	}
	for n, want := range cases {
		got := CPEs(n)
		if want == "" && len(got) != 0 || want != "" && (len(got) != 1 || got[0] != want) {
			t.Errorf("%q: %v", n, got)
		}
	}
}

func TestRanges(t *testing.T) {
	es := []Entry{
		{CVE: "CVE-2023-38831", Ranges: []Range{{CPE: "rarlab:winrar", EndExcluding: "6.23"}}},
		{CVE: "CVE-2022-0001", Ranges: []Range{{CPE: "rarlab:winrar", StartIncluding: "5.0", EndIncluding: "5.50"}}},
		{CVE: "CVE-2020-0002", Ranges: []Range{{CPE: "rarlab:winrar", Version: "5.61"}}},
		{CVE: "CVE-2020-0003", Ranges: []Range{{CPE: "rarlab:winrar"}}},
	}
	got := match(es, []string{"rarlab:winrar"}, "6.02")
	if len(got) != 1 || got[0].CVE != "CVE-2023-38831" {
		t.Fatalf("6.02: %+v", got)
	}
	if got := match(es, []string{"rarlab:winrar"}, "6.23"); len(got) != 0 {
		t.Fatalf("6.23: %+v", got)
	}
	if got := match(es, []string{"rarlab:winrar"}, "5.50"); len(got) != 2 || got[0].CVE != "CVE-2023-38831" {
		t.Fatalf("5.50: %+v", got)
	}
	if got := match(es, []string{"rarlab:winrar"}, "5.61"); len(got) != 2 {
		t.Fatalf("5.61: %+v", got)
	}
	if got := match(es, []string{"google:chrome"}, "1.0"); len(got) != 0 {
		t.Fatal("other product")
	}
}

func TestEmbedded(t *testing.T) {
	if Size() < 20 || GeneratedAt() == "" {
		t.Fatalf("base embarquée : %d entrées, %q", Size(), GeneratedAt())
	}
	m := Match("WinRAR 6.02 (64-bit)", "6.02.0")
	found := false
	for _, e := range m {
		found = found || e.CVE == "CVE-2023-38831"
	}
	if !found {
		t.Errorf("WinRAR 6.02 : %+v", m)
	}
	if m := Match("Google Chrome", "999.0.0.0"); len(m) != 0 {
		t.Errorf("Chrome futur : %+v", m)
	}
}
