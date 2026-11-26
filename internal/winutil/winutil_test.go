package winutil

import "testing"

func TestPaths(t *testing.T) {
	if NormPath(`"C:\Program Files\App\"`) != `c:\program files\app` {
		t.Fatal(NormPath(`"C:\Program Files\App\"`))
	}
	if NormPath(`C:\`) != `c:\` {
		t.Fatal("racine")
	}
	if JoinWin(`C:\Windows`, `System32`, `\drivers`) != `C:\Windows\System32\drivers` {
		t.Fatal(JoinWin(`C:\Windows`, `System32`, `\drivers`))
	}
	if DirWin(`C:\a\b.exe`) != `C:\a` || DirWin(`C:\b.exe`) != `C:\` || BaseWin(`C:\a\b.exe`) != "b.exe" {
		t.Fatal("dir/base")
	}
	cases := map[string]string{
		`"C:\Program Files\X\x.exe" -k`:                 `C:\Program Files\X\x.exe`,
		`C:\Windows\system32\svchost.exe -k netsvcs -p`: `C:\Windows\system32\svchost.exe`,
		`C:\Program Files\Y\y.exe /run`:                 `C:\Program Files\Y\y.exe`,
	}
	for in, want := range cases {
		if got := ExePathFromCommand(in); got != want {
			t.Errorf("%q → %q, attendu %q", in, got, want)
		}
	}
	if FixNTPath(`\SystemRoot\System32\drivers\x.sys`, `C:\Windows`) != `C:\Windows\System32\drivers\x.sys` {
		t.Fatal("ntpath")
	}
}

func TestWinHTTP(t *testing.T) {
	b := []byte{0x18, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 14, 0, 0, 0}
	b = append(b, []byte("proxy.lan:8080")...)
	b = append(b, 7, 0, 0, 0)
	b = append(b, []byte("<local>")...)
	p, by, d := ParseWinHTTPSettings(b)
	if p != "proxy.lan:8080" || by != "<local>" || d {
		t.Fatal(p, by, d)
	}
	_, _, d = ParseWinHTTPSettings([]byte{0x18, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	if !d {
		t.Fatal("direct")
	}
}
