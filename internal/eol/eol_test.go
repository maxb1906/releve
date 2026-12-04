package eol

import (
	"testing"
	"time"
)

func TestLookup(t *testing.T) {
	now := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)
	s, ok := Check("python", "3.9.13", now)
	if !ok || s.Cycle != "3.9" || !s.Expired {
		t.Fatalf("python 3.9 : %+v %v", s, ok)
	}
	if s, ok := Check("dotnetfx", "4.8.1", now); !ok || s.Cycle != "4.8.1" || s.Expired {
		t.Fatalf("dotnetfx : %+v", s)
	}
	if s, ok := Check("oracle-jdk", "1.8.0_202", now); !ok || s.Cycle != "8" {
		t.Fatalf("java 8 : %+v", s)
	}
	if s, ok := Check("vcredist", "2010", now); !ok || !s.Expired {
		t.Fatalf("vcredist : %+v", s)
	}
	if _, ok := Check("windows", "11-24h2-w", now); !ok {
		t.Fatal("windows 11 24h2")
	}
	p, c := WindowsCycle("Windows 11 Pro", "24H2", "Professional", "Client")
	if p != "windows" || c != "11-24h2-w" {
		t.Fatal(p, c)
	}
	if GeneratedAt() == "" {
		t.Fatal("date de génération")
	}
}

func TestSoftwareAlias(t *testing.T) {
	cases := map[string]string{
		"Mozilla Firefox (x64 fr)":           "firefox",
		"Google Chrome":                      "chrome",
		"PostgreSQL 13 ":                     "postgresql",
		"MySQL Server 8.0":                   "mysql",
		"Oracle VM VirtualBox 6.1.40":        "virtualbox",
		"Veeam Backup & Replication":         "veeam-backup-and-replication",
		"Notepad++ (64-bit x64)":             "notepad-plus-plus",
		"LibreOffice 7.5.3.2":                "libreoffice",
		"LibreOffice 7.5 Help Pack (French)": "",
		"Apache Tomcat 9.0 Tomcat9":          "tomcat",
		"PHP Manager for IIS":                "php",
		"Microsoft Edge":                     "",
		"Google Chrome Remote Desktop Host":  "",
	}
	for n, want := range cases {
		if got := Software(n); got != want {
			t.Errorf("%q: %q, attendu %q", n, got, want)
		}
	}
	now := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	if st, ok := Check("virtualbox", "6.1.40", now); !ok || !st.Expired {
		t.Errorf("VirtualBox 6.1 : %+v %v", st, ok)
	}
	if _, ok := Check("firefox", "abc", now); ok {
		t.Error("version illisible : inconnu")
	}
}
