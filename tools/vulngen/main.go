// Commande vulngen : régénère internal/vuln/data.json depuis le catalogue KEV
// de la CISA et la NVD (plages de versions). Exécutée AU BUILD uniquement
// (go generate) : le binaire Relevé n'accède jamais au réseau.
//
//	go run ./tools/vulngen -o internal/vuln/data.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/vuln"
)

const (
	kevURL = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"
	nvdURL = "https://services.nvd.nist.gov/rest/json/cves/2.0?cveId="
)

type kev struct {
	Vulnerabilities []struct {
		CVE       string `json:"cveID"`
		Vendor    string `json:"vendorProject"`
		Product   string `json:"product"`
		Name      string `json:"vulnerabilityName"`
		DateAdded string `json:"dateAdded"`
	} `json:"vulnerabilities"`
}

type nvd struct {
	Vulnerabilities []struct {
		CVE struct {
			Metrics struct {
				V31 []struct {
					Data struct {
						Score float64 `json:"baseScore"`
					} `json:"cvssData"`
				} `json:"cvssMetricV31"`
			} `json:"metrics"`
			Configurations []struct {
				Nodes []struct {
					Match []struct {
						Vulnerable     bool   `json:"vulnerable"`
						Criteria       string `json:"criteria"`
						StartIncluding string `json:"versionStartIncluding"`
						StartExcluding string `json:"versionStartExcluding"`
						EndIncluding   string `json:"versionEndIncluding"`
						EndExcluding   string `json:"versionEndExcluding"`
					} `json:"cpeMatch"`
				} `json:"nodes"`
			} `json:"configurations"`
		} `json:"cve"`
	} `json:"vulnerabilities"`
}

func get(c *http.Client, url string, v any) error {
	for try := 0; try < 5; try++ {
		req, _ := http.NewRequest("GET", url, nil)
		if k := os.Getenv("NVD_API_KEY"); k != "" && strings.HasPrefix(url, nvdURL) {
			req.Header.Set("apiKey", k)
		}
		resp, err := c.Do(req)
		if err == nil && resp.StatusCode == 200 {
			err = json.NewDecoder(resp.Body).Decode(v)
			_ = resp.Body.Close()
			return err
		}
		if resp != nil {
			_ = resp.Body.Close()
		}
		time.Sleep(time.Duration(10*(try+1)) * time.Second)
	}
	return fmt.Errorf("%s : échec", url)
}

func main() {
	out := flag.String("o", "internal/vuln/data.json", "fichier de sortie")
	flag.Parse()
	c := &http.Client{Timeout: 60 * time.Second}
	var k kev
	if err := get(c, kevURL, &k); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cpes := map[string]bool{}
	for _, p := range vuln.Products {
		cpes[p.CPE] = true
	}
	pause := 6500 * time.Millisecond
	if os.Getenv("NVD_API_KEY") != "" {
		pause = 700 * time.Millisecond
	}
	var entries []vuln.Entry
	seen := map[string]bool{}
	for _, v := range k.Vulnerabilities {
		keep := false
		for _, p := range vuln.Products {
			if strings.EqualFold(v.Vendor, p.KEVVendor) && strings.Contains(strings.ToLower(v.Product), strings.ToLower(p.KEVProduct)) {
				keep = true
			}
		}
		if !keep || seen[v.CVE] {
			continue
		}
		seen[v.CVE] = true
		time.Sleep(pause)
		var n nvd
		if err := get(c, nvdURL+v.CVE, &n); err != nil {
			fmt.Fprintln(os.Stderr, v.CVE, err)
			continue
		}
		e := vuln.Entry{CVE: v.CVE, Name: v.Name, KEVAdded: v.DateAdded}
		for _, x := range n.Vulnerabilities {
			if m := x.CVE.Metrics.V31; len(m) > 0 {
				e.CVSS = m[0].Data.Score
			}
			for _, cfg := range x.CVE.Configurations {
				for _, node := range cfg.Nodes {
					for _, m := range node.Match {
						f := strings.Split(m.Criteria, ":") // cpe:2.3:a:vendor:product:version:…
						if !m.Vulnerable || len(f) < 6 || f[2] != "a" {
							continue
						}
						key := f[3] + ":" + f[4]
						if !cpes[key] {
							continue
						}
						r := vuln.Range{CPE: key, StartIncluding: m.StartIncluding, StartExcluding: m.StartExcluding, EndIncluding: m.EndIncluding, EndExcluding: m.EndExcluding}
						if f[5] != "*" && f[5] != "-" {
							r.Version = f[5]
						}
						e.Ranges = append(e.Ranges, r)
					}
				}
			}
		}
		if len(e.Ranges) > 0 {
			entries = append(entries, e)
		}
		fmt.Fprintf(os.Stderr, "%s %d plages\n", v.CVE, len(e.Ranges))
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].CVE < entries[j].CVE })
	d := map[string]any{"generated_at": time.Now().UTC().Format("2006-01-02"),
		"source": "CISA KEV + NVD API 2.0 (plages de versions)", "entries": entries}
	b, _ := json.MarshalIndent(d, "", " ")
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("écrit", *out, len(entries), "vulnérabilités")
}
