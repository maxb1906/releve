// Package cli implémente la ligne de commande de Relevé :
// snapshot, diff, report, focus, fleet, alerts, demo, version.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/maxb1906/releve/internal/alerts"
	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/collect/all"
	"github.com/maxb1906/releve/internal/demo"
	"github.com/maxb1906/releve/internal/diff"
	"github.com/maxb1906/releve/internal/eol"
	"github.com/maxb1906/releve/internal/fleet"
	"github.com/maxb1906/releve/internal/focus"
	"github.com/maxb1906/releve/internal/report"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/version"
)

// Stdout et Stderr sont remplaçables (tests, console attachée sous Windows).
var (
	Stdout io.Writer = os.Stdout
	Stderr io.Writer = os.Stderr
)

const usage = `Relevé %s — inventaire applicatif et diff d'environnement Windows (lecture seule, sans réseau)

Usage :
  releve                                 lance l'interface graphique
  releve snapshot [options]              relève ce poste et écrit un fichier .releve
  releve diff A.releve B.releve [opt.]   compare deux relevés (A = référence)
  releve report X.releve [options]       exporte un relevé (html, csv, xlsx, json)
  releve focus C:\app\client.exe         résout les DLL d'un exécutable sur ce poste
  releve focus app.exe --compare A B     compare la résolution entre deux relevés
  releve fleet DOSSIER [options]         vue parc d'un dossier de relevés
  releve alerts X.releve                 affiche les alertes d'un relevé
  releve demo [-o DOSSIER]               écrit deux relevés de démonstration
  releve version

Options de snapshot :
  -o CHEMIN            fichier ou dossier de sortie (ex. \\nas\releves\)
  --label TEXTE        libellé du relevé (défaut : nom du poste)
  --focus EXE          analyse aussi cet exécutable (répétable)
  --only a,b           collecteurs à exécuter      --skip a,b   collecteurs à ignorer
  --timeout 60s        délai par collecteur
  --portable-path P    dossier supplémentaire pour les portables (répétable)
  --portable-exclude P dossier exclu du scan des portables (répétable)
  --include-keys       inclut les clés de licence complètes (chiffrement obligatoire)
  --password MDP       chiffre le fichier (AES-256-GCM) ; aussi via RELEVE_PASSWORD
  --json               écrit du JSON brut lisible au lieu du .releve compressé
  -q                   silencieux

Options de diff :
  --html F / --csv F / --xlsx F / --json F   exports
  --all                inclut les éléments identiques
  --noise              désactive le filtre anti-bruit
  --category a,b       restreint aux catégories (software, runtime, cert, license, env, dll, driver, firewall, service, focus)
  --top N              nombre d'écarts affichés (défaut 40, 0 = tous)

Options de report :  --format html|csv|xlsx|json  -o FICHIER  --show-keys
Options de fleet :   --html F  --csv F  --xlsx F  --category a,b  --cert-days 90

Collecteurs : %s
`

// Run exécute la ligne de commande et renvoie le code de sortie.
func Run(args []string) int {
	if len(args) == 0 {
		fmt.Fprintf(Stdout, usage, version.Version, strings.Join(all.Names(), ", "))
		return 0
	}
	cmd, rest := args[0], args[1:]
	var err error
	switch strings.TrimLeft(cmd, "-/") {
	case "snapshot", "releve", "relever":
		err = cmdSnapshot(rest)
	case "diff", "compare", "comparer":
		err = cmdDiff(rest)
	case "report", "rapport", "export":
		err = cmdReport(rest)
	case "focus":
		err = cmdFocus(rest)
	case "fleet", "parc":
		err = cmdFleet(rest)
	case "alerts", "alertes":
		err = cmdAlerts(rest)
	case "demo":
		err = cmdDemo(rest)
	case "version", "v":
		fmt.Fprintf(Stdout, "Relevé %s (table EOL du %s)\n", version.Version, eol.GeneratedAt())
	case "help", "h", "?", "aide":
		fmt.Fprintf(Stdout, usage, version.Version, strings.Join(all.Names(), ", "))
	default:
		fmt.Fprintf(Stderr, "commande inconnue : %s (releve help)\n", cmd)
		return 7
	}
	if err != nil {
		var ue usageError
		if errors.As(err, &ue) {
			fmt.Fprintln(Stderr, "erreur :", err)
			return 7 // mauvaise utilisation (contrat v2)
		}
		fmt.Fprintln(Stderr, "erreur :", err)
		return 3 // erreur d'exécution (contrat v2)
	}
	return 0
}

type usageError string

func (u usageError) Error() string { return string(u) }

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

// parse accepte les options avant ou après les arguments positionnels.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	fs.SetOutput(io.Discard)
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, usageError(err.Error())
		}
		args = fs.Args()
		if len(args) == 0 {
			return pos, nil
		}
		pos = append(pos, args[0])
		args = args[1:]
	}
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func password(flagVal string) string {
	if flagVal != "" {
		return flagVal
	}
	return os.Getenv("RELEVE_PASSWORD")
}

func load(path, pw string) (*snapshot.Snapshot, error) {
	s, err := snapshot.ReadFile(path, password(pw))
	if errors.Is(err, snapshot.ErrPasswordRequired) {
		return nil, fmt.Errorf("%s est chiffré : utilisez --password ou RELEVE_PASSWORD", path)
	}
	if err != nil {
		return nil, fmt.Errorf("%s : %w", path, err)
	}
	return s, nil
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// ---- snapshot ----

func cmdSnapshot(args []string) error {
	fs := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	out := fs.String("o", "", "")
	label := fs.String("label", "", "")
	only := fs.String("only", "", "")
	skip := fs.String("skip", "", "")
	timeout := fs.Duration("timeout", 0, "")
	keys := fs.Bool("include-keys", false, "")
	pw := fs.String("password", "", "")
	asJSON := fs.Bool("json", false, "")
	quiet := fs.Bool("q", false, "")
	var focusExes, pp, pe multi
	fs.Var(&focusExes, "focus", "")
	fs.Var(&pp, "portable-path", "")
	fs.Var(&pe, "portable-exclude", "")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	p := password(*pw)
	if *keys && p == "" && !*asJSON {
		return usageError("--include-keys exige --password (ou RELEVE_PASSWORD) : l'export complet est chiffré")
	}
	if *keys && *asJSON {
		return usageError("--include-keys est incompatible avec --json (export en clair interdit)")
	}
	opts := &collect.Options{IncludeKeys: *keys, Timeout: *timeout, Only: splitList(*only), Skip: splitList(*skip),
		FocusExes: focusExes, PortablePaths: pp, PortableExclude: pe, Label: *label}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	start := time.Now()
	snap := collect.Run(ctx, all.Collectors(), opts, func(name string, done, total int, run snapshot.CollectorRun) {
		if !*quiet {
			fmt.Fprintf(Stderr, "  [%2d/%d] %-22s %-11s %5d entité(s) %6d ms\n", done, total, name, run.Status, run.Entities, run.DurationMs)
		}
	})
	path := outputPath(*out, snap, *asJSON)
	var err error
	if *asJSON {
		var b []byte
		b, err = snapshot.Marshal(snap)
		if err == nil {
			err = os.WriteFile(path, b, 0o600)
		}
	} else {
		err = snapshot.WriteFile(path, snap, p)
	}
	if err != nil {
		return err
	}
	if !*quiet {
		al := alerts.Count(alerts.Compute(snap, alerts.DefaultThresholds, time.Now()))
		mode := "administrateur"
		if snap.Degraded {
			mode = "utilisateur standard (mode dégradé)"
		}
		fmt.Fprintf(Stdout, "Relevé de %s : %d entités en %s, %s.\nAlertes : %d critique(s), %d avertissement(s).\nÉcrit : %s\n",
			snap.Name(), len(snap.Entities), time.Since(start).Round(100*time.Millisecond), mode, al[alerts.Critical], al[alerts.Warning], path)
	}
	return nil
}

func outputPath(out string, s *snapshot.Snapshot, asJSON bool) string {
	ext := snapshot.Extension
	if asJSON {
		ext = ".json"
	}
	name := unsafeName.ReplaceAllString(s.Name(), "_") + "_" + s.CreatedAt.Local().Format("20060102-1504") + ext
	if out == "" {
		return name
	}
	if strings.HasSuffix(out, `\`) || strings.HasSuffix(out, "/") {
		return filepath.Join(out, name)
	}
	if st, err := os.Stat(out); err == nil && st.IsDir() {
		return filepath.Join(out, name)
	}
	return out
}

// ---- diff ----

func cmdDiff(args []string) error {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	html := fs.String("html", "", "")
	csvOut := fs.String("csv", "", "")
	xlsx := fs.String("xlsx", "", "")
	jsonOut := fs.String("json", "", "")
	allF := fs.Bool("all", false, "")
	noise := fs.Bool("noise", false, "")
	cats := fs.String("category", "", "")
	top := fs.Int("top", 40, "")
	pw := fs.String("password", "", "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usageError("usage : releve diff A.releve B.releve")
	}
	a, err := load(pos[0], *pw)
	if err != nil {
		return err
	}
	b, err := load(pos[1], *pw)
	if err != nil {
		return err
	}
	r := diff.Compare(a, b, diff.Options{IncludeSame: *allF, KeepNoise: *noise, Categories: splitList(*cats)})
	printDiff(Stdout, r, *top)
	o := report.Options{}
	if *html != "" {
		if err := writeFile(*html, func(w io.Writer) error { return report.DiffHTML(w, r, o) }); err != nil {
			return err
		}
	}
	if *csvOut != "" {
		if err := writeFile(*csvOut, func(w io.Writer) error { return report.CSV(w, report.DiffTable(r)) }); err != nil {
			return err
		}
	}
	if *xlsx != "" {
		if err := writeFile(*xlsx, func(w io.Writer) error { return report.XLSX(w, []report.Table{report.DiffTable(r)}) }); err != nil {
			return err
		}
	}
	if *jsonOut != "" {
		if err := writeJSON(*jsonOut, r); err != nil {
			return err
		}
	}
	return nil
}

func printDiff(w io.Writer, r *diff.Result, top int) {
	fmt.Fprintf(w, "A : %s (%s)\nB : %s (%s)\n", r.A.Name, r.A.CreatedAt.Local().Format("02/01/2006 15:04"), r.B.Name, r.B.CreatedAt.Local().Format("02/01/2006 15:04"))
	for _, wn := range r.Warnings {
		fmt.Fprintln(w, "⚠", wn)
	}
	counts := map[string]int{}
	for _, c := range r.Changes {
		counts[c.Type]++
	}
	fmt.Fprintf(w, "%d absent(s) de B · %d en plus sur B · %d modifié(s) · %d ignoré(s) (bruit)\n\n", counts[diff.Removed], counts[diff.Added], counts[diff.Modified], r.Ignored)
	sym := map[string]string{diff.Removed: "-", diff.Added: "+", diff.Modified: "~", diff.Same: "="}
	n := 0
	for _, c := range r.Changes {
		if top > 0 && n >= top {
			fmt.Fprintf(w, "… %d autre(s) écart(s) (--top 0 pour tout afficher, --html pour le rapport complet)\n", len(r.Changes)-n)
			break
		}
		n++
		fmt.Fprintf(w, "%s %3d  %-13s %s\n", sym[c.Type], c.Score, snapshot.CategoryLabel(c.Category), c.Name)
		switch c.Type {
		case diff.Modified:
			for _, f := range c.Fields {
				fmt.Fprintf(w, "         %s : %s → %s\n", f.Field, orEmpty(f.A), orEmpty(f.B))
			}
		case diff.Removed:
			if c.A.Version != "" {
				fmt.Fprintf(w, "         A : %s\n", c.A.Version)
			}
		case diff.Added:
			if c.B.Version != "" {
				fmt.Fprintf(w, "         B : %s\n", c.B.Version)
			}
		}
	}
	if len(r.Changes) == 0 {
		fmt.Fprintln(w, "Aucun écart significatif.")
	}
}

func orEmpty(s string) string {
	if s == "" {
		return "∅"
	}
	return s
}

func writeFile(path string, f func(io.Writer) error) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := f(file); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	fmt.Fprintln(Stderr, "Écrit :", path)
	return nil
}

func writeJSON(path string, v any) error {
	return writeFile(path, func(w io.Writer) error {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	})
}

// ---- report ----

func cmdReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	format := fs.String("format", "html", "")
	out := fs.String("o", "", "")
	showKeys := fs.Bool("show-keys", false, "")
	pw := fs.String("password", "", "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageError("usage : releve report X.releve [--format html|csv|xlsx|json] [-o fichier]")
	}
	s, err := load(pos[0], *pw)
	if err != nil {
		return err
	}
	if *out == "" {
		*out = strings.TrimSuffix(pos[0], filepath.Ext(pos[0])) + "." + *format
	}
	o := report.Options{ShowKeys: *showKeys}
	switch *format {
	case "html":
		return writeFile(*out, func(w io.Writer) error { return report.InventoryHTML(w, s, o) })
	case "csv":
		return writeFile(*out, func(w io.Writer) error { return report.CSV(w, report.FlatTable(s, o)) })
	case "xlsx":
		return writeFile(*out, func(w io.Writer) error { return report.XLSX(w, report.InventoryTables(s, o)) })
	case "json":
		if !*showKeys {
			s = report.MaskSnapshot(s)
		}
		return writeJSON(*out, s)
	}
	return usageError("format inconnu : " + *format)
}

// ---- focus ----

func cmdFocus(args []string) error {
	fs := flag.NewFlagSet("focus", flag.ContinueOnError)
	compare := fs.Bool("compare", false, "")
	jsonOut := fs.String("json", "", "")
	all := fs.Bool("all", false, "")
	pw := fs.String("password", "", "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if *compare {
		if len(pos) != 3 {
			return usageError("usage : releve focus client.exe --compare A.releve B.releve")
		}
		return focusCompare(pos[0], pos[1], pos[2], *pw)
	}
	if len(pos) != 1 {
		return usageError(`usage : releve focus C:\chemin\application.exe`)
	}
	env, err := focus.LocalEnv()
	if err != nil {
		return fmt.Errorf("l'analyse locale n'est possible que sous Windows (utilisez --compare avec deux relevés)")
	}
	r, err := focus.Analyze(focus.OSFS{}, env, pos[0])
	if err != nil {
		return err
	}
	printFocus(Stdout, r, *all)
	if *jsonOut != "" {
		return writeJSON(*jsonOut, r)
	}
	return nil
}

func printFocus(w io.Writer, r *focus.Result, showAll bool) {
	fmt.Fprintf(w, "%s — %s %s, version %s\n", r.Exe, r.Info.Machine, r.Info.Subsystem, orEmpty(r.Info.Version))
	fmt.Fprintf(w, "%d dépendance(s) : %d manquante(s), %d masquée(s), %d architecture incompatible\n\n",
		len(r.Flat), r.Counts[focus.StatusMissing], r.Counts[focus.StatusShadowed], r.Counts[focus.StatusArch])
	label := map[string]string{focus.StatusMissing: "MANQUANTE", focus.StatusArch: "ARCH ≠", focus.StatusShadowed: "MASQUÉE", focus.StatusOK: "ok",
		focus.StatusSystem: "système", focus.StatusKnown: "KnownDLL", focus.StatusAPISet: "API set"}
	for _, n := range r.SortedFlat() {
		if !showAll && (n.Status == focus.StatusAPISet || n.Status == focus.StatusKnown) {
			continue
		}
		delay := ""
		if n.DelayLoad {
			delay = " (différée)"
		}
		fmt.Fprintf(w, "%-10s %-34s %-16s %s%s\n", label[n.Status], n.Name, orEmpty(n.Version), n.Resolved, delay)
		if n.Note != "" && n.Status != focus.StatusAPISet {
			fmt.Fprintf(w, "           ↳ %s\n", n.Note)
		}
	}
	if len(r.Requirements) > 0 {
		fmt.Fprintln(w, "\nRuntimes exigés :")
		for _, q := range r.Requirements {
			fmt.Fprintf(w, "  - %s %s %s (%s)\n", q.Name, q.Version, q.Arch, q.Source)
		}
	}
	for _, wn := range r.Warnings {
		fmt.Fprintln(w, "ℹ", wn)
	}
	fmt.Fprintln(w, "\nEstimation explicative : SxS, SetDllDirectory et LoadLibrary dynamiques ne sont pas simulés.")
}

func focusCompare(exe, pa, pb, pw string) error {
	a, err := load(pa, pw)
	if err != nil {
		return err
	}
	b, err := load(pb, pw)
	if err != nil {
		return err
	}
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(exe, `\`, "/")))
	filter := func(s *snapshot.Snapshot) *snapshot.Snapshot {
		c := *s
		c.Entities = nil
		for _, e := range s.Entities {
			if e.Category == snapshot.CatFocus && strings.HasPrefix(e.Key, snapshot.MakeKey(snapshot.CatFocus, base)+":") {
				c.Entities = append(c.Entities, e)
			}
		}
		return &c
	}
	fa, fb := filter(a), filter(b)
	if len(fa.Entities) == 0 || len(fb.Entities) == 0 {
		return fmt.Errorf("aucune analyse de %s dans l'un des relevés : relevez chaque poste avec « releve snapshot --focus %s »", base, exe)
	}
	r := diff.Compare(fa, fb, diff.Options{IncludeSame: true})
	fmt.Fprintf(Stdout, "Focus %s — A : %s · B : %s\n\n%-34s %-28s %-28s\n", base, a.Name(), b.Name(), "DLL", "A", "B")
	for _, c := range r.Changes {
		cell := func(e *snapshot.Entity) string {
			if e == nil {
				return "—"
			}
			return fmt.Sprintf("%s %s", orEmpty(e.Version), e.Attr("status"))
		}
		mark := "  "
		if c.Type != diff.Same {
			mark = "≠ "
		}
		fmt.Fprintf(Stdout, "%s%-32s %-28s %-28s\n", mark, c.Name, cell(c.A), cell(c.B))
		if c.Type != diff.Same && c.B != nil && c.B.Attr("note") != "" {
			fmt.Fprintf(Stdout, "  ↳ B : %s\n", c.B.Attr("note"))
		}
	}
	return nil
}

// ---- fleet ----

func cmdFleet(args []string) error {
	fs := flag.NewFlagSet("fleet", flag.ContinueOnError)
	html := fs.String("html", "", "")
	csvOut := fs.String("csv", "", "")
	xlsx := fs.String("xlsx", "", "")
	cats := fs.String("category", "", "")
	days := fs.Int("cert-days", 90, "")
	pw := fs.String("password", "", "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageError("usage : releve fleet DOSSIER [--html parc.html]")
	}
	snaps, _, warns := fleet.LoadDir(pos[0], password(*pw))
	for _, w := range warns {
		fmt.Fprintln(Stderr, "⚠", w)
	}
	if len(snaps) == 0 {
		return fmt.Errorf("aucun relevé lisible dans %s", pos[0])
	}
	f := fleet.Build(snaps, splitList(*cats), *days, time.Now())
	div := 0
	for _, r := range f.Rows {
		if r.Divergent {
			div++
		}
	}
	fmt.Fprintf(Stdout, "%d poste(s), %d élément(s) suivis, %d divergent(s), %d certificat(s) expirant sous %d jours\n", len(f.Machines), len(f.Rows), div, len(f.Certs), *days)
	for _, m := range f.Machines {
		fmt.Fprintf(Stdout, "  %-24s %-30s critiques=%d avertissements=%d\n", m.Name, m.OS, m.Alerts[alerts.Critical], m.Alerts[alerts.Warning])
	}
	if *html != "" {
		if err := writeFile(*html, func(w io.Writer) error { return report.FleetHTML(w, f, report.Options{}) }); err != nil {
			return err
		}
	}
	if *csvOut != "" {
		if err := writeFile(*csvOut, func(w io.Writer) error { return report.CSV(w, report.FleetTables(f)[0]) }); err != nil {
			return err
		}
	}
	if *xlsx != "" {
		return writeFile(*xlsx, func(w io.Writer) error { return report.XLSX(w, report.FleetTables(f)) })
	}
	return nil
}

// ---- alerts ----

func cmdAlerts(args []string) error {
	fs := flag.NewFlagSet("alerts", flag.ContinueOnError)
	crit := fs.Int("cert-critical", 30, "")
	warn := fs.Int("cert-warning", 90, "")
	pw := fs.String("password", "", "")
	pos, err := parse(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usageError("usage : releve alerts X.releve")
	}
	s, err := load(pos[0], *pw)
	if err != nil {
		return err
	}
	as := alerts.Compute(s, alerts.Thresholds{CertCriticalDays: *crit, CertWarningDays: *warn}, time.Now())
	lbl := map[string]string{alerts.Critical: "CRITIQUE", alerts.Warning: "ATTENTION", alerts.Info: "info"}
	for _, a := range as {
		fmt.Fprintf(Stdout, "%-9s %s\n", lbl[a.Severity], a.Title)
		if a.Detail != "" {
			fmt.Fprintf(Stdout, "          %s\n", a.Detail)
		}
	}
	if len(as) == 0 {
		fmt.Fprintln(Stdout, "Aucune alerte.")
	}
	return nil
}

// ---- demo ----

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	out := fs.String("o", ".", "")
	if _, err := parse(fs, args); err != nil {
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	for _, s := range demo.Fleet() {
		p := filepath.Join(*out, s.Name()+snapshot.Extension)
		if err := snapshot.WriteFile(p, s, ""); err != nil {
			return err
		}
		fmt.Fprintln(Stdout, "Écrit :", p)
	}
	fmt.Fprintf(Stdout, "Essayez : releve diff %s %s\n", filepath.Join(*out, "PHARMA-REF.releve"), filepath.Join(*out, "PHARMA-CAISSE2.releve"))
	return nil
}
