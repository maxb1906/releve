// Commande eolgen : régénère internal/eol/data.json depuis endoflife.date.
// Exécutée AU BUILD uniquement (go generate) : le binaire Relevé n'accède jamais au réseau.
//
//	go run ./tools/eolgen -o internal/eol/data.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"time"
)

var products = []string{
	"dotnet", "dotnetfx", "python", "nodejs", "powershell", "eclipse-temurin", "oracle-jdk", "amazon-corretto",
	"azul-zulu", "microsoft-build-of-openjdk", "windows", "windows-server", "office", "mssqlserver",
	// Logiciels courants reconnus par alias (internal/eol/alias.go).
	"firefox", "chrome", "php", "postgresql", "mysql", "mariadb", "virtualbox", "veeam-backup-and-replication",
	"notepad-plus-plus", "tomcat", "libreoffice",
}

type release struct {
	Cycle  string `json:"cycle"`
	EOL    string `json:"eol,omitempty"`
	IsEOL  bool   `json:"is_eol"`
	LTS    bool   `json:"lts,omitempty"`
	Latest string `json:"latest,omitempty"`
	Label  string `json:"label,omitempty"`
}

type data struct {
	GeneratedAt string               `json:"generated_at"`
	Source      string               `json:"source"`
	Products    map[string][]release `json:"products"`
}

// Produits absents d'endoflife.date, maintenus à la main (dates Microsoft Lifecycle).
var manual = map[string][]release{
	"vcredist": {
		{Cycle: "2005", EOL: "2016-04-12", IsEOL: true}, {Cycle: "2008", EOL: "2018-04-10", IsEOL: true},
		{Cycle: "2010", EOL: "2020-07-14", IsEOL: true}, {Cycle: "2012", EOL: "2023-01-10", IsEOL: true},
		{Cycle: "2013", EOL: "2024-04-09", IsEOL: true}, {Cycle: "2015-2022"},
	},
	"sqlncli": {{Cycle: "11", EOL: "2022-07-12", IsEOL: true, Label: "SQL Server Native Client 11"}, {Cycle: "10", EOL: "2019-07-09", IsEOL: true}},
}

func main() {
	out := flag.String("o", "internal/eol/data.json", "fichier de sortie")
	flag.Parse()
	d := data{GeneratedAt: time.Now().UTC().Format("2006-01-02"), Source: "https://endoflife.date (API v1) + tables manuelles", Products: map[string][]release{}}
	for k, v := range manual {
		d.Products[k] = v
	}
	client := &http.Client{Timeout: 30 * time.Second}
	for _, p := range products {
		resp, err := client.Get("https://endoflife.date/api/v1/products/" + p)
		if err != nil {
			fmt.Fprintln(os.Stderr, p, err)
			os.Exit(1)
		}
		var body struct {
			Result struct {
				Releases []struct {
					Name    string  `json:"name"`
					Label   string  `json:"label"`
					IsLts   bool    `json:"isLts"`
					IsEol   bool    `json:"isEol"`
					EolFrom *string `json:"eolFrom"`
					Latest  *struct {
						Name string `json:"name"`
					} `json:"latest"`
				} `json:"releases"`
			} `json:"result"`
		}
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil {
			fmt.Fprintln(os.Stderr, p, err)
			os.Exit(1)
		}
		for _, r := range body.Result.Releases {
			rel := release{Cycle: r.Name, IsEOL: r.IsEol, LTS: r.IsLts, Label: r.Label}
			if r.EolFrom != nil {
				rel.EOL = *r.EolFrom
			}
			if r.Latest != nil {
				rel.Latest = r.Latest.Name
			}
			d.Products[p] = append(d.Products[p], rel)
		}
		sort.SliceStable(d.Products[p], func(i, j int) bool { return d.Products[p][i].Cycle > d.Products[p][j].Cycle })
	}
	b, _ := json.MarshalIndent(d, "", " ")
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("écrit", *out)
}
