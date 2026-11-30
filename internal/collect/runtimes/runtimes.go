// Package runtimes relève les runtimes critiques en versions exactes :
// Java, .NET Framework, .NET 5+, Visual C++, navigateurs et WebView2,
// accès aux données (ODBC, OLE DB), VBA, PowerShell, Python, Node.
package runtimes

import (
	"bufio"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève tous les runtimes.
type Collector struct{}

func (Collector) Name() string                  { return "runtimes" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 90 * time.Second }

// DataAccess relève pilotes ODBC, DSN et fournisseurs OLE DB.
type DataAccess struct{}

func (DataAccess) Name() string                  { return "runtimes.dataaccess" }
func (DataAccess) NeedsAdmin() bool              { return false }
func (DataAccess) DefaultTimeout() time.Duration { return 90 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}, DataAccess{}} }

// DotNetFrameworkFromRelease convertit la valeur Release de NDP\v4\Full.
// Table : https://learn.microsoft.com/dotnet/framework/migration-guide/how-to-determine-which-versions-are-installed
func DotNetFrameworkFromRelease(rel uint64) string {
	switch {
	case rel >= 533320:
		return "4.8.1"
	case rel >= 528040:
		return "4.8"
	case rel >= 461808:
		return "4.7.2"
	case rel >= 461308:
		return "4.7.1"
	case rel >= 460798:
		return "4.7"
	case rel >= 394802:
		return "4.6.2"
	case rel >= 394254:
		return "4.6.1"
	case rel >= 393295:
		return "4.6"
	case rel >= 379893:
		return "4.5.2"
	case rel >= 378675:
		return "4.5.1"
	case rel >= 378389:
		return "4.5"
	}
	return "4.0"
}

// ParseJavaRelease lit le fichier « release » d'un JDK/JRE.
func ParseJavaRelease(content string) map[string]string {
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(content))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"`)
	}
	return out
}

// JavaVendor devine l'éditeur d'un JDK à partir de IMPLEMENTOR ou du chemin.
func JavaVendor(implementor, path string) string {
	s := strings.ToLower(implementor + " " + path)
	switch {
	case strings.Contains(s, "adoptium") || strings.Contains(s, "temurin") || strings.Contains(s, "adoptopenjdk"):
		return "Eclipse Temurin"
	case strings.Contains(s, "azul") || strings.Contains(s, "zulu"):
		return "Azul Zulu"
	case strings.Contains(s, "amazon") || strings.Contains(s, "corretto"):
		return "Amazon Corretto"
	case strings.Contains(s, "microsoft"):
		return "Microsoft"
	case strings.Contains(s, "bellsoft") || strings.Contains(s, "liberica"):
		return "BellSoft Liberica"
	case strings.Contains(s, "semeru") || strings.Contains(s, "ibm"):
		return "IBM Semeru"
	case strings.Contains(s, "red hat") || strings.Contains(s, "redhat"):
		return "Red Hat"
	case strings.Contains(s, "oracle") || strings.Contains(s, `\java\j`):
		return "Oracle"
	}
	if implementor != "" {
		return implementor
	}
	return "inconnu"
}

var vcRe = regexp.MustCompile(`(?i)Microsoft Visual C\+\+ (\d{4})(?:-(\d{4}))?\b.*?\b(x86|x64|arm64)\b`)

// ParseVCRedist reconnaît une entrée Uninstall de redistribuable VC++.
// Renvoie la famille (2005..2015-2022) et l'architecture.
func ParseVCRedist(name string) (family, arch string, ok bool) {
	l := strings.ToLower(name)
	if !strings.Contains(l, "redistributable") && !strings.Contains(l, "runtime") {
		return "", "", false
	}
	m := vcRe.FindStringSubmatch(name)
	if m == nil {
		return "", "", false
	}
	return normalizeVCFamily(m[1]), strings.ToLower(m[3]), true
}

func normalizeVCFamily(f string) string {
	y, _ := strconv.Atoi(f[:4])
	if y >= 2015 {
		return "2015-2022"
	}
	return f[:4]
}
