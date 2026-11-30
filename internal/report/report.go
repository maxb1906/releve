// Package report produit les exports : rapport HTML autonome (un seul fichier
// partageable), CSV et XLSX, pour un relevé, une comparaison ou un parc.
package report

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/csv"
	"fmt"
	"html/template"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/diff"
	"github.com/maxb1906/releve/internal/eol"
	"github.com/maxb1906/releve/internal/fleet"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/version"
)

//go:embed assets/report.html assets/report.css assets/report.js
var assets embed.FS

// Options règle les rapports.
type Options struct {
	ShowKeys   bool // afficher les clés de licence complètes si présentes
	Now        time.Time
	Thresholds alerts.Thresholds
}

var tpl = template.Must(template.New("r").Funcs(template.FuncMap{
	"fmtTime": func(t time.Time) string { return t.Local().Format("02/01/2006 15:04") },
	"sev": func(s string) string {
		return map[string]string{"critical": "critique", "warning": "attention", "info": "info"}[s]
	},
	"typeLabel": TypeLabel,
	"catLabel":  snapshot.CategoryLabel,
	"lower":     strings.ToLower,
	"search": func(e snapshot.Entity) string {
		return strings.ToLower(e.Name + " " + e.Version + " " + e.Publisher + " " + e.Kind + " " + e.Attr("path"))
	},
}).ParseFS(assets, "assets/report.html"))

// TypeLabel traduit un type d'écart.
func TypeLabel(t string) string {
	switch t {
	case diff.Added:
		return "en plus sur B"
	case diff.Removed:
		return "absent de B"
	case diff.Modified:
		return "modifié"
	}
	return "identique"
}

type common struct {
	Title, ToolVersion, Generated, EOLDate string
	CSS                                    template.CSS
	JS                                     template.JS
	ShowKeys                               bool
}

func newCommon(title string, o Options) common {
	css, _ := assets.ReadFile("assets/report.css")
	js, _ := assets.ReadFile("assets/report.js")
	return common{Title: title, ToolVersion: version.Version, Generated: o.Now.Local().Format("02/01/2006 15:04"),
		EOLDate: eol.GeneratedAt(), CSS: template.CSS(css), JS: template.JS(js), ShowKeys: o.ShowKeys}
}

func (o *Options) defaults() {
	if o.Now.IsZero() {
		o.Now = time.Now()
	}
}

// MaskSnapshot renvoie une copie du relevé dont les clés de licence complètes sont masquées.
func MaskSnapshot(s *snapshot.Snapshot) *snapshot.Snapshot {
	c := *s
	c.Entities = make([]snapshot.Entity, len(s.Entities))
	for i, e := range s.Entities {
		if e.Category == snapshot.CatLicense && e.Attr("key_full") == "true" {
			attrs := map[string]string{}
			for k, v := range e.Attrs {
				attrs[k] = v
			}
			k := strings.ReplaceAll(attrs["key"], "-", "")
			if len(k) >= 5 {
				attrs["key"] = "XXXXX-XXXXX-XXXXX-XXXXX-" + k[len(k)-5:]
			}
			delete(attrs, "key_full")
			e.Attrs = attrs
		}
		c.Entities[i] = e
	}
	c.ContainsKeys = false
	return &c
}

type catBlock struct {
	ID, Label string
	Count     int
	Entities  []snapshot.Entity
}

// InventoryHTML écrit le rapport d'inventaire d'un relevé.
func InventoryHTML(w io.Writer, s *snapshot.Snapshot, o Options) error {
	o.defaults()
	if !o.ShowKeys {
		s = MaskSnapshot(s)
	}
	al := alerts.Compute(s, o.Thresholds, o.Now)
	var cats []catBlock
	for _, c := range snapshot.Categories {
		es := s.ByCategory(c)
		if len(es) == 0 {
			continue
		}
		sort.SliceStable(es, func(i, j int) bool { return strings.ToLower(es[i].Name) < strings.ToLower(es[j].Name) })
		cats = append(cats, catBlock{ID: "cat-" + c, Label: snapshot.CategoryLabel(c), Count: len(es), Entities: es})
	}
	return tpl.ExecuteTemplate(w, "inventory", struct {
		common
		Snap       *snapshot.Snapshot
		Cats       []catBlock
		Alerts     []alerts.Alert
		AlertCount map[string]int
	}{newCommon("Relevé — "+s.Name(), o), s, cats, al, alerts.Count(al)})
}

// DiffHTML écrit le rapport de comparaison.
func DiffHTML(w io.Writer, r *diff.Result, o Options) error {
	o.defaults()
	counts := map[string]int{}
	hasSame := false
	total := 0
	for _, c := range r.Changes {
		counts[c.Type]++
		if c.Type == diff.Same {
			hasSame = true
		} else {
			total++
		}
	}
	type statRow struct {
		Label string
		S     diff.Stats
	}
	var rows []statRow
	for _, c := range snapshot.Categories {
		if st, ok := r.Stats[c]; ok {
			rows = append(rows, statRow{snapshot.CategoryLabel(c), st})
		}
	}
	return tpl.ExecuteTemplate(w, "diff", struct {
		common
		Diff     *diff.Result
		Counts   map[string]int
		Total    int
		HasSame  bool
		StatRows []statRow
	}{newCommon("Comparaison "+r.A.Name+" ↔ "+r.B.Name, o), r, counts, total, hasSame, rows})
}

// FleetHTML écrit le rapport de parc.
func FleetHTML(w io.Writer, f *fleet.Fleet, o Options) error {
	o.defaults()
	return tpl.ExecuteTemplate(w, "fleet", struct {
		common
		Fleet *fleet.Fleet
	}{newCommon("Vue parc", o), f})
}

// ---- Tableaux (CSV / XLSX) ----

// Table est une feuille de données.
type Table struct {
	Name   string
	Header []string
	Rows   [][]string
}

// InventoryTables convertit un relevé en feuilles (une par catégorie + alertes).
func InventoryTables(s *snapshot.Snapshot, o Options) []Table {
	o.defaults()
	if !o.ShowKeys {
		s = MaskSnapshot(s)
	}
	var out []Table
	al := alerts.Compute(s, o.Thresholds, o.Now)
	at := Table{Name: "Alertes", Header: []string{"Gravité", "Catégorie", "Règle", "Alerte", "Détail"}}
	for _, a := range al {
		at.Rows = append(at.Rows, []string{a.Severity, a.Category, a.Rule, a.Title, a.Detail})
	}
	out = append(out, at)
	for _, c := range snapshot.Categories {
		es := s.ByCategory(c)
		if len(es) == 0 {
			continue
		}
		t := Table{Name: snapshot.CategoryLabel(c), Header: []string{"Clé", "Type", "Nom", "Version", "Éditeur", "Arch.", "Attributs"}}
		for _, e := range es {
			t.Rows = append(t.Rows, []string{e.Key, e.Kind, e.Name, e.Version, e.Publisher, e.Arch, attrString(e.Attrs)})
		}
		out = append(out, t)
	}
	return out
}

// FlatTable renvoie toutes les entités dans une seule feuille (export CSV).
func FlatTable(s *snapshot.Snapshot, o Options) Table {
	if !o.ShowKeys {
		s = MaskSnapshot(s)
	}
	t := Table{Name: "Inventaire", Header: []string{"Machine", "Catégorie", "Type", "Nom", "Version", "Éditeur", "Arch.", "Clé", "Attributs"}}
	for _, e := range s.Entities {
		t.Rows = append(t.Rows, []string{s.Name(), e.Category, e.Kind, e.Name, e.Version, e.Publisher, e.Arch, e.Key, attrString(e.Attrs)})
	}
	return t
}

// DiffTable convertit une comparaison en feuille.
func DiffTable(r *diff.Result) Table {
	t := Table{Name: "Comparaison", Header: []string{"Pertinence", "Écart", "Catégorie", "Type", "Élément", "A (" + r.A.Name + ")", "B (" + r.B.Name + ")", "Champs modifiés", "Raison"}}
	for _, c := range r.Changes {
		a, b := "", ""
		if c.A != nil {
			a = c.A.Version
		}
		if c.B != nil {
			b = c.B.Version
		}
		var fs []string
		for _, f := range c.Fields {
			fs = append(fs, fmt.Sprintf("%s: %s → %s", f.Field, f.A, f.B))
		}
		t.Rows = append(t.Rows, []string{fmt.Sprint(c.Score), TypeLabel(c.Type), snapshot.CategoryLabel(c.Category), c.Kind, c.Name, a, b, strings.Join(fs, " | "), c.Reason})
	}
	return t
}

// FleetTables convertit la vue parc en feuilles.
func FleetTables(f *fleet.Fleet) []Table {
	m := Table{Name: "Matrice", Header: []string{"Catégorie", "Type", "Élément", "Éditeur", "Arch.", "Divergent"}}
	for _, mc := range f.Machines {
		m.Header = append(m.Header, mc.Name)
	}
	for _, r := range f.Rows {
		row := []string{snapshot.CategoryLabel(r.Category), r.Kind, r.Name, r.Publisher, r.Arch, map[bool]string{true: "oui", false: "non"}[r.Divergent]}
		row = append(row, r.Versions...)
		m.Rows = append(m.Rows, row)
	}
	c := Table{Name: "Certificats", Header: []string{"Poste", "Certificat", "Magasin", "Expire le", "Jours restants", "Empreinte"}}
	for _, x := range f.Certs {
		c.Rows = append(c.Rows, []string{x.Machine, x.Name, x.Store, x.NotAfter, fmt.Sprint(x.DaysLeft), x.Thumbprint})
	}
	p := Table{Name: "Postes", Header: []string{"Poste", "Système", "Arch.", "Relevé du", "Critiques", "Avertissements", "Entités"}}
	for _, x := range f.Machines {
		p.Rows = append(p.Rows, []string{x.Name, x.OS, x.Arch, x.CreatedAt.Format("2006-01-02 15:04"), fmt.Sprint(x.Alerts["critical"]), fmt.Sprint(x.Alerts["warning"]), fmt.Sprint(x.Entities)})
	}
	return []Table{m, p, c}
}

func attrString(m map[string]string) string {
	if len(m) == 0 {
		return ""
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = k + "=" + m[k]
	}
	return strings.Join(parts, "; ")
}

// CSV écrit une table au format CSV (séparateur « ; », BOM UTF-8 pour Excel).
func CSV(w io.Writer, t Table) error {
	if _, err := w.Write([]byte("\xef\xbb\xbf")); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	cw.UseCRLF = true
	if err := cw.Write(t.Header); err != nil {
		return err
	}
	for _, r := range t.Rows {
		if err := cw.Write(sanitizeRow(r)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// sanitizeRow neutralise l'injection de formules dans les tableurs.
func sanitizeRow(r []string) []string {
	out := make([]string, len(r))
	for i, v := range r {
		if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) && !isNumber(v) {
			v = "'" + v
		}
		out[i] = v
	}
	return out
}

func isNumber(s string) bool {
	for i, r := range s {
		if !(r >= '0' && r <= '9' || r == '.' || (i == 0 && r == '-')) {
			return false
		}
	}
	return len(s) > 0
}

// XLSX écrit un classeur Office Open XML minimal (une feuille par table, sans dépendance).
func XLSX(w io.Writer, tables []Table) error {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	put := func(name, content string) error {
		f, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, content)
		return err
	}
	var sheets, rels, overrides strings.Builder
	used := map[string]bool{}
	for i, t := range tables {
		n := i + 1
		name := sheetName(t.Name, used)
		fmt.Fprintf(&sheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, xmlEsc(name), n, n)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, n, n)
		fmt.Fprintf(&overrides, `<Override PartName="/xl/worksheets/sheet%d.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, n)
		if err := put(fmt.Sprintf("xl/worksheets/sheet%d.xml", n), sheetXML(t)); err != nil {
			return err
		}
	}
	nst := len(tables) + 1
	fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>`, nst)
	files := map[string]string{
		"[Content_Types].xml":        `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` + overrides.String() + `</Types>`,
		"_rels/.rels":                `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
		"xl/workbook.xml":            `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` + sheets.String() + `</sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rels.String() + `</Relationships>`,
		"xl/styles.xml":              `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts><fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf/></cellStyleXfs><cellXfs count="2"><xf fontId="0"/><xf fontId="1" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>`,
	}
	for _, name := range []string{"[Content_Types].xml", "_rels/.rels", "xl/workbook.xml", "xl/_rels/workbook.xml.rels", "xl/styles.xml"} {
		if err := put(name, files[name]); err != nil {
			return err
		}
	}
	if err := z.Close(); err != nil {
		return err
	}
	_, err := w.Write(buf.Bytes())
	return err
}

func sheetName(n string, used map[string]bool) string {
	r := strings.NewReplacer(":", " ", "\\", " ", "/", " ", "?", " ", "*", " ", "[", "(", "]", ")")
	n = r.Replace(n)
	if len([]rune(n)) > 31 {
		n = string([]rune(n)[:31])
	}
	base, i := n, 2
	for used[strings.ToLower(n)] {
		n = fmt.Sprintf("%s %d", base, i)
		i++
	}
	used[strings.ToLower(n)] = true
	return n
}

func colName(i int) string {
	s := ""
	for i++; i > 0; i = (i - 1) / 26 {
		s = string(rune('A'+(i-1)%26)) + s
	}
	return s
}

func sheetXML(t Table) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetViews><sheetView workbookViewId="0"><pane ySplit="1" topLeftCell="A2" activePane="bottomLeft" state="frozen"/></sheetView></sheetViews><sheetData>`)
	row := func(n int, cells []string, style int) {
		fmt.Fprintf(&b, `<row r="%d">`, n)
		for i, c := range cells {
			if len(c) > 32000 {
				c = c[:32000]
			}
			fmt.Fprintf(&b, `<c r="%s%d" t="inlineStr"`, colName(i), n)
			if style > 0 {
				fmt.Fprintf(&b, ` s="%d"`, style)
			}
			fmt.Fprintf(&b, `><is><t xml:space="preserve">%s</t></is></c>`, xmlEsc(c))
		}
		b.WriteString(`</row>`)
	}
	row(1, t.Header, 1)
	for i, r := range t.Rows {
		row(i+2, r, 0)
	}
	b.WriteString(`</sheetData>`)
	if len(t.Header) > 0 {
		fmt.Fprintf(&b, `<autoFilter ref="A1:%s%d"/>`, colName(len(t.Header)-1), len(t.Rows)+1)
	}
	b.WriteString(`</worksheet>`)
	return b.String()
}

func xmlEsc(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '&':
			b.WriteString("&amp;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '\t' || r == '\n' || r == '\r' || r >= 0x20 && r != 0xFFFE && r != 0xFFFF:
			b.WriteRune(r)
		}
	}
	return b.String()
}
