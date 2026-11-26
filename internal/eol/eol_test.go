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
