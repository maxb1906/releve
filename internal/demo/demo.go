// Package demo fabrique deux relevés réalistes (poste qui marche / poste qui plante)
// pour les tests, la démonstration de la GUI et la documentation.
package demo

import (
	"fmt"
	"time"

	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/version"
)

type builder struct{ s *snapshot.Snapshot }

func (b *builder) e(cat, kind, name, ver, arch string, key []string, attrs map[string]string) {
	prefix := []string{cat, kind}
	if cat == snapshot.CatFocus {
		prefix = []string{cat} // même forme que focus.Entities : focus:<exe>:<dll>
	}
	b.s.Entities = append(b.s.Entities, snapshot.Entity{
		Key: snapshot.MakeKey(append(prefix, key...)...), Category: cat, Kind: kind,
		Name: name, Version: ver, Arch: arch, Attrs: attrs,
	})
}

func base(host string, now time.Time) *builder {
	return &builder{s: &snapshot.Snapshot{
		Schema: snapshot.SchemaVersion, Tool: version.Tool, ToolVersion: version.Version,
		CreatedAt: now, Label: host,
		Host: snapshot.Host{Hostname: host, Domain: "pharma.local", User: `PHARMA\tech`, OSName: "Windows 11 Pro",
			OSDisplayVersion: "24H2", OSBuild: "26100.2314", OSEdition: "Professional", OSInstallType: "Client",
			Arch: "x64", ProcessArch: "x64", Elevated: true, Manufacturer: "Dell Inc.", Model: "OptiPlex 7010"},
		Collectors: []snapshot.CollectorRun{
			{Name: "software.installed", Status: "ok", DurationMs: 412}, {Name: "runtimes", Status: "ok", DurationMs: 880},
			{Name: "runtimes.dataaccess", Status: "ok", DurationMs: 1320}, {Name: "certs", Status: "ok", DurationMs: 210},
			{Name: "licenses", Status: "ok", DurationMs: 1610}, {Name: "env", Status: "ok", DurationMs: 95},
			{Name: "dlls", Status: "ok", DurationMs: 640}, {Name: "drivers", Status: "ok", DurationMs: 3900},
			{Name: "firewall", Status: "ok", DurationMs: 720}, {Name: "services", Status: "ok", DurationMs: 160},
		},
	}}
}

func common(b *builder, now time.Time) {
	sw := func(name, ver, pub string) {
		b.s.Entities = append(b.s.Entities, snapshot.Entity{
			Key:      snapshot.MakeKey("software", "installed", name, pub, ver),
			Category: "software", Kind: "win32", Name: name, Version: ver, Publisher: pub, Arch: "x64",
			Attrs: map[string]string{"scope": "machine", "install_date": "20260310"},
		})
	}
	sw("7-Zip 24.08 (x64)", "24.08", "Igor Pavlov")
	sw("Adobe Acrobat Reader (64-bit)", "25.001.20531", "Adobe")
	sw("Microsoft 365 Apps for business - fr-fr", "16.0.18129.20158", "Microsoft Corporation")
	sw("PharmaGest Client", "9.4.2", "PharmaSoft SA")
	b.e("runtime", "dotnetfx", ".NET Framework 4", "4.8.1", "", []string{"4"}, map[string]string{"release": "533325"})
	b.e("runtime", "dotnet", "Microsoft.WindowsDesktop.App", "8.0.11", "x64", []string{"microsoft.windowsdesktop.app", "x64", "8.0.11"}, nil)
	b.e("runtime", "webview2", "WebView2 Runtime", "131.0.2903.70", "", []string{"webview2 runtime"}, map[string]string{"scope": "machine"})
	b.e("runtime", "powershell", "Windows PowerShell", "5.1.26100.1", "", []string{"windows"}, nil)
	b.e("runtime", "odbc-driver", "SQL Server", "10.0.26100.1", "x86", []string{"x86", "sql server"}, map[string]string{"driver": `C:\Windows\SysWOW64\SQLSRV32.dll`})
	b.e("cert", "localmachine/root", "Microsoft Root Certificate Authority 2011", "2036-03-22", "", []string{"localmachine", "root", "8F43288AD272F3103B6FB1428485EA3014C0BCFE"},
		map[string]string{"thumbprint": "8F43288AD272F3103B6FB1428485EA3014C0BCFE", "store": "Root", "location": "LocalMachine", "not_after": "2036-03-22T23:13:04Z", "sig_alg": "SHA256-RSA", "root_origin": "microsoft", "self_signed": "true"})
	b.e("env", "codepage", "Page de code ANSI (ACP)", "1252", "", []string{"acp"}, nil)
	b.e("env", "timezone", "Fuseau horaire", "Romance Standard Time", "", []string{"timezone"}, nil)
	b.e("env", "tls", "SCHANNEL TLS 1.2 (client)", "défaut OS", "", []string{"TLS 1.2", "Client"}, nil)
	b.e("license", "windows", "Windows 11 Pro", "", "", []string{"installed"}, map[string]string{"status": "Activé", "channel": "OEM", "key": "XXXXX-XXXXX-XXXXX-XXXXX-3V66T"})
	b.e("dll", "system", "msvcp140.dll", "14.40.33810.0", "x86", []string{"x86", "msvcp140.dll"}, map[string]string{"path": `C:\Windows\SysWOW64\msvcp140.dll`})
	b.e("service", "service", "Spouleur d'impression", "automatique · en cours", "", []string{"spooler"}, map[string]string{"start": "automatique", "state": "en cours", "account": "LocalSystem"})
	b.e("firewall", "profile", "Profil domaine", "activé", "", []string{"domaine"}, map[string]string{"active": "true"})
	b.e("driver", "printer", "HP LaserJet Pro M404", "61.250.1.24923", "", []string{"printer", "hp laserjet pro m404", "hp", "61.250.1.24923"}, map[string]string{"signed": "true", "date": "2023-06-12"})
	b.e("env", "var", "TEMP", `%USERPROFILE%\AppData\Local\Temp`, "", []string{"user", "TEMP"}, map[string]string{"volatile": "true", "scope": "user"})
	_ = now
}

// Snapshots renvoie le poste de référence (A, fonctionne) et le poste en panne (B).
func Snapshots() (*snapshot.Snapshot, *snapshot.Snapshot) {
	now := time.Date(2026, 11, 26, 9, 30, 0, 0, time.UTC)
	a := base("PHARMA-REF", now)
	common(a, now)
	b := base("PHARMA-CAISSE2", now.Add(20*time.Minute))
	b.s.Host.Model = "OptiPlex 3000"
	common(b, now)

	// --- A : poste de référence ---
	a.e("runtime", "vcredist", "Visual C++ 2015-2022", "14.40.33810.0", "x86", []string{"2015-2022", "x86"}, nil)
	a.e("runtime", "java", "Java 17 JRE (Eclipse Temurin)", "17.0.13", "x64", []string{"x64", "eclipse temurin", "17", "17.0.13"},
		map[string]string{"home": `C:\Program Files\Eclipse Adoptium\jre-17.0.13.11-hotspot`, "wins_path": "true", "path_rank": "1"})
	a.e("runtime", "path-winner", "java.exe (PATH)", "17.0.13", "", []string{"java"}, map[string]string{"path": `C:\Program Files\Eclipse Adoptium\jre-17.0.13.11-hotspot\bin\java.exe`, "occurrences": "1"})
	a.e("runtime", "odbc-driver", "ODBC Driver 18 for SQL Server", "2018.184.2.1", "x86", []string{"x86", "odbc driver 18 for sql server"}, map[string]string{"driver": `C:\Windows\SysWOW64\msodbcsql18.dll`})
	a.e("runtime", "odbc-dsn", "PHARMAGEST", "", "x86", []string{"system", "x86", "pharmagest"}, map[string]string{"driver_name": "ODBC Driver 18 for SQL Server", "cfg_server": "srv-sql01", "cfg_database": "PHARMA"})
	a.e("env", "regional", "Séparateur décimal", ",", "", []string{"sDecimal"}, nil)
	a.e("env", "regional", "Format de date court", "dd/MM/yyyy", "", []string{"sShortDate"}, nil)
	a.e("env", "tls-dotnet", ".NET v4.0.30319 SchUseStrongCrypto (x86)", "1", "", []string{"v4.0.30319", "x86", "SchUseStrongCrypto"}, nil)
	a.e("env", "path", `C:\Program Files\Eclipse Adoptium\jre-17.0.13.11-hotspot\bin`, "", "", []string{"system", `c:\program files\eclipse adoptium\jre-17.0.13.11-hotspot\bin`}, map[string]string{"exists": "true", "position": "1"})
	a.e("cert", "localmachine/my", "caisse.pharma.local", "2027-09-30", "", []string{"localmachine", "my", "1A2B3C4D5E6F708192A3B4C5D6E7F80910A1B2C3"},
		map[string]string{"thumbprint": "1A2B3C4D5E6F708192A3B4C5D6E7F80910A1B2C3", "store": "My", "location": "LocalMachine", "not_after": "2027-09-30T12:00:00Z", "sig_alg": "SHA256-RSA", "private_key": "true", "eku": "clientAuth"})
	a.e("focus", "dll", "msvcp140.dll", "14.40.33810.0", "x86", []string{"pharmagest.exe", "msvcp140.dll"},
		map[string]string{"exe": `C:\PharmaGest\pharmagest.exe`, "resolved": `C:\Windows\SysWOW64\msvcp140.dll`, "via": "system32", "status": "ok"})
	a.e("focus", "dll", "msodbcsql18.dll", "2018.184.2.1", "x86", []string{"pharmagest.exe", "msodbcsql18.dll"},
		map[string]string{"exe": `C:\PharmaGest\pharmagest.exe`, "resolved": `C:\Windows\SysWOW64\msodbcsql18.dll`, "via": "system32", "status": "ok", "delay_load": "true"})

	// --- B : poste qui plante ---
	b.e("runtime", "vcredist", "Visual C++ 2015-2022", "14.29.30139.0", "x86", []string{"2015-2022", "x86"}, nil)
	b.e("runtime", "java", "Java 8 JRE (Oracle)", "1.8.0_202", "x86", []string{"x86", "oracle", "8", "1.8.0_202"},
		map[string]string{"home": `C:\Program Files (x86)\Java\jre1.8.0_202`, "wins_path": "true", "path_rank": "1"})
	b.e("runtime", "java", "Java 17 JRE (Eclipse Temurin)", "17.0.13", "x64", []string{"x64", "eclipse temurin", "17", "17.0.13"},
		map[string]string{"home": `C:\Program Files\Eclipse Adoptium\jre-17.0.13.11-hotspot`, "path_rank": "2"})
	b.e("runtime", "path-winner", "java.exe (PATH)", "8.0.2020.8", "", []string{"java"}, map[string]string{"path": `C:\ProgramData\Oracle\Java\javapath\java.exe`, "occurrences": "2"})
	b.e("env", "regional", "Séparateur décimal", ".", "", []string{"sDecimal"}, nil)
	b.e("env", "regional", "Format de date court", "dd/MM/yyyy", "", []string{"sShortDate"}, nil)
	b.e("env", "tls-dotnet", ".NET v4.0.30319 SchUseStrongCrypto (x86)", "absent", "", []string{"v4.0.30319", "x86", "SchUseStrongCrypto"}, nil)
	b.e("env", "path", `C:\ProgramData\Oracle\Java\javapath`, "", "", []string{"system", `c:\programdata\oracle\java\javapath`}, map[string]string{"exists": "true", "position": "1"})
	b.e("env", "path", `C:\Program Files\Eclipse Adoptium\jre-17.0.13.11-hotspot\bin`, "", "", []string{"system", `c:\program files\eclipse adoptium\jre-17.0.13.11-hotspot\bin`}, map[string]string{"exists": "true", "position": "2"})
	b.e("env", "path", `C:\Outils\Ancien`, "", "", []string{"system", `c:\outils\ancien`}, map[string]string{"exists": "false", "position": "3"})
	b.e("cert", "localmachine/my", "caisse2.pharma.local", "2026-12-10", "", []string{"localmachine", "my", "99AA88BB77CC66DD55EE44FF3300112233445566"},
		map[string]string{"thumbprint": "99AA88BB77CC66DD55EE44FF3300112233445566", "store": "My", "location": "LocalMachine", "not_after": "2026-12-10T12:00:00Z", "sig_alg": "SHA1-RSA", "private_key": "true", "eku": "clientAuth"})
	b.e("cert", "localmachine/root", "Fortinet_CA_SSL", "2034-01-01", "", []string{"localmachine", "root", "ABCDEF0123456789ABCDEF0123456789ABCDEF01"},
		map[string]string{"thumbprint": "ABCDEF0123456789ABCDEF0123456789ABCDEF01", "store": "Root", "location": "LocalMachine", "not_after": "2034-01-01T00:00:00Z", "sig_alg": "SHA256-RSA", "root_origin": "added", "self_signed": "true"})
	b.e("software", "win32", "Python 3.9.13 (64-bit)", "3.9.13", "x64", []string{"python 3.9.13 (64-bit)"}, nil)
	b.e("runtime", "python", "Python 3.9", "3.9.13", "x64", []string{"x64", "3.9", "machine"}, map[string]string{"path": `C:\Program Files\Python39\python.exe`})
	b.e("focus", "dll", "msvcp140.dll", "14.0.24215.1", "x86", []string{"pharmagest.exe", "msvcp140.dll"},
		map[string]string{"exe": `C:\PharmaGest\pharmagest.exe`, "resolved": `C:\PharmaGest\msvcp140.dll`, "via": "app-dir", "status": "shadowed",
			"note": "masque une version plus récente (14.29.30139.0) de SysWOW64"})
	b.e("focus", "dll", "msodbcsql18.dll", "", "x86", []string{"pharmagest.exe", "msodbcsql18.dll"},
		map[string]string{"exe": `C:\PharmaGest\pharmagest.exe`, "status": "missing", "delay_load": "true"})
	for _, s := range []*snapshot.Snapshot{a.s, b.s} {
		s.Normalize()
	}
	return a.s, b.s
}

// Fleet renvoie un petit parc de démonstration (5 postes).
func Fleet() []*snapshot.Snapshot {
	a, b := Snapshots()
	out := []*snapshot.Snapshot{a, b}
	for i := 3; i <= 5; i++ {
		x, _ := Snapshots()
		x.Label = fmt.Sprintf("PHARMA-CAISSE%d", i)
		x.Host.Hostname = x.Label
		if i == 4 {
			for j := range x.Entities {
				if x.Entities[j].Name == "7-Zip 24.08 (x64)" {
					x.Entities[j].Version = "23.01"
				}
			}
		}
		out = append(out, x)
	}
	return out
}
