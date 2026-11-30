package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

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

// App expose au frontend les fonctions de Relevé.
type App struct {
	ctx   context.Context
	mu    sync.Mutex
	snaps map[string]*loaded
	seq   int
	fleet *fleet.Fleet
}

type loaded struct {
	snap *snapshot.Snapshot
	path string
}

// NewApp crée l'application.
func NewApp() *App { return &App{snaps: map[string]*loaded{}} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// AppInfo décrit l'environnement d'exécution.
type AppInfo struct {
	Version    string        `json:"version"`
	EOLDate    string        `json:"eol_date"`
	Platform   string        `json:"platform"`
	CanCollect bool          `json:"can_collect"`
	Host       snapshot.Host `json:"host"`
	Collectors []string      `json:"collectors"`
}

// Info renvoie les informations de l'application et de la machine.
func (a *App) Info() AppInfo {
	return AppInfo{Version: version.Version, EOLDate: eol.GeneratedAt(), Platform: runtime.GOOS + "/" + runtime.GOARCH,
		CanCollect: runtime.GOOS == "windows", Host: collect.HostInfoFunc(), Collectors: all.Names()}
}

// Summary résume un relevé chargé.
type Summary struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Path         string         `json:"path"`
	CreatedAt    time.Time      `json:"created_at"`
	Host         snapshot.Host  `json:"host"`
	Entities     int            `json:"entities"`
	Counts       map[string]int `json:"counts"`
	Alerts       map[string]int `json:"alerts"`
	Degraded     bool           `json:"degraded"`
	ContainsKeys bool           `json:"contains_keys"`
	HasFocus     []string       `json:"has_focus"`
}

func (a *App) register(s *snapshot.Snapshot, path string) Summary {
	a.mu.Lock()
	a.seq++
	id := fmt.Sprintf("s%d", a.seq)
	a.snaps[id] = &loaded{snap: s, path: path}
	a.mu.Unlock()
	return summarize(id, s, path)
}

func summarize(id string, s *snapshot.Snapshot, path string) Summary {
	counts := map[string]int{}
	focusSet := map[string]bool{}
	for _, e := range s.Entities {
		counts[e.Category]++
		if e.Category == snapshot.CatFocus && e.Kind == "exe" {
			focusSet[e.Name] = true
		}
	}
	var fx []string
	for k := range focusSet {
		fx = append(fx, k)
	}
	sort.Strings(fx)
	return Summary{ID: id, Name: s.Name(), Path: path, CreatedAt: s.CreatedAt, Host: s.Host, Entities: len(s.Entities),
		Counts: counts, Alerts: alerts.Count(alerts.Compute(s, alerts.DefaultThresholds, time.Now())), Degraded: s.Degraded,
		ContainsKeys: s.ContainsKeys, HasFocus: fx}
}

func (a *App) get(id string) (*loaded, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	l, ok := a.snaps[id]
	if !ok {
		return nil, fmt.Errorf("relevé %s introuvable", id)
	}
	return l, nil
}

// List renvoie les relevés chargés.
func (a *App) List() []Summary {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []Summary
	for id, l := range a.snaps {
		out = append(out, summarize(id, l.snap, l.path))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Close décharge un relevé.
func (a *App) Close(id string) {
	a.mu.Lock()
	delete(a.snaps, id)
	a.mu.Unlock()
}

// CollectRequest règle un relevé local.
type CollectRequest struct {
	Label       string   `json:"label"`
	IncludeKeys bool     `json:"include_keys"`
	FocusExes   []string `json:"focus_exes"`
	Skip        []string `json:"skip"`
}

// Progress est émis pendant la collecte (évènement « collect:progress »).
type Progress struct {
	Name     string `json:"name"`
	Done     int    `json:"done"`
	Total    int    `json:"total"`
	Status   string `json:"status"`
	Entities int    `json:"entities"`
}

// CollectLocal relève ce poste.
func (a *App) CollectLocal(req CollectRequest) (Summary, error) {
	if runtime.GOOS != "windows" {
		return Summary{}, errors.New("le relevé n'est possible que sous Windows : ouvrez un relevé existant ou la démonstration")
	}
	opts := &collect.Options{Label: req.Label, IncludeKeys: req.IncludeKeys, FocusExes: req.FocusExes, Skip: req.Skip}
	s := collect.Run(a.ctx, all.Collectors(), opts, func(name string, done, total int, run snapshot.CollectorRun) {
		wruntime.EventsEmit(a.ctx, "collect:progress", Progress{name, done, total, run.Status, run.Entities})
	})
	return a.register(s, ""), nil
}

// LoadDemo charge les relevés de démonstration.
func (a *App) LoadDemo() []Summary {
	var out []Summary
	x, y := demo.Snapshots()
	for _, s := range []*snapshot.Snapshot{x, y} {
		out = append(out, a.register(s, ""))
	}
	return out
}

// ErrPassword est renvoyée (texte) quand un relevé chiffré exige une phrase de passe.
const ErrPassword = "PASSWORD_REQUIRED"

// PickSnapshotFiles ouvre un sélecteur de fichiers de relevés.
func (a *App) PickSnapshotFiles() ([]string, error) {
	return wruntime.OpenMultipleFilesDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Ouvrir des relevés",
		Filters: []wruntime.FileFilter{{DisplayName: "Relevés (*.releve, *.json)", Pattern: "*.releve;*.json"}},
	})
}

// OpenSnapshot charge un relevé ; renvoie l'erreur PASSWORD_REQUIRED si chiffré sans phrase de passe.
func (a *App) OpenSnapshot(path, password string) (Summary, error) {
	s, err := snapshot.ReadFile(path, password)
	if errors.Is(err, snapshot.ErrPasswordRequired) {
		return Summary{}, errors.New(ErrPassword)
	}
	if err != nil {
		return Summary{}, err
	}
	return a.register(s, path), nil
}

// GetSnapshot renvoie un relevé (clés masquées sauf reveal).
func (a *App) GetSnapshot(id string, reveal bool) (*snapshot.Snapshot, error) {
	l, err := a.get(id)
	if err != nil {
		return nil, err
	}
	if reveal {
		return l.snap, nil
	}
	return report.MaskSnapshot(l.snap), nil
}

// Alerts calcule les alertes d'un relevé.
func (a *App) Alerts(id string, th alerts.Thresholds) ([]alerts.Alert, error) {
	l, err := a.get(id)
	if err != nil {
		return nil, err
	}
	return alerts.Compute(l.snap, th, time.Now()), nil
}

// Compare compare deux relevés chargés.
func (a *App) Compare(idA, idB string, opts diff.Options) (*diff.Result, error) {
	la, err := a.get(idA)
	if err != nil {
		return nil, err
	}
	lb, err := a.get(idB)
	if err != nil {
		return nil, err
	}
	return diff.Compare(report.MaskSnapshot(la.snap), report.MaskSnapshot(lb.snap), opts), nil
}

// PickExe ouvre un sélecteur d'exécutable.
func (a *App) PickExe() (string, error) {
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title:   "Choisir un exécutable à analyser",
		Filters: []wruntime.FileFilter{{DisplayName: "Exécutables (*.exe, *.dll)", Pattern: "*.exe;*.dll"}},
	})
}

// FocusView est une analyse locale avec exigences vérifiées.
type FocusView struct {
	Result *focus.Result       `json:"result"`
	Flat   []*focus.Node       `json:"flat"`
	Reqs   []focus.Requirement `json:"reqs"`
}

// FocusLocal analyse un exécutable sur ce poste ; checkID (optionnel) sert à vérifier les runtimes exigés.
func (a *App) FocusLocal(exe, checkID string) (*FocusView, error) {
	env, err := focus.LocalEnv()
	if err != nil {
		return nil, errors.New("l'analyse locale n'est possible que sous Windows ; comparez plutôt deux relevés faits avec --focus")
	}
	r, err := focus.Analyze(focus.OSFS{}, env, exe)
	if err != nil {
		return nil, err
	}
	v := &FocusView{Result: r, Flat: r.SortedFlat(), Reqs: r.Requirements}
	if l, err := a.get(checkID); err == nil {
		v.Reqs = focus.Check(r.Requirements, l.snap)
	}
	return v, nil
}

// FocusIntoSnapshot ajoute l'analyse d'un exécutable à un relevé chargé (pour la comparer).
func (a *App) FocusIntoSnapshot(id, exe string) (Summary, error) {
	l, err := a.get(id)
	if err != nil {
		return Summary{}, err
	}
	env, err := focus.LocalEnv()
	if err != nil {
		return Summary{}, errors.New("analyse locale impossible hors Windows")
	}
	r, err := focus.Analyze(focus.OSFS{}, env, exe)
	if err != nil {
		return Summary{}, err
	}
	a.mu.Lock()
	l.snap.Entities = append(l.snap.Entities, focus.Entities(r, os.Getenv("USERPROFILE"))...)
	l.snap.Normalize()
	a.mu.Unlock()
	return summarize(id, l.snap, l.path), nil
}

// FleetView est la vue parc avec ses avertissements de chargement.
type FleetView struct {
	Fleet    *fleet.Fleet `json:"fleet"`
	Dir      string       `json:"dir"`
	Warnings []string     `json:"warnings"`
}

// PickDirectory ouvre un sélecteur de dossier.
func (a *App) PickDirectory() (string, error) {
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: "Dossier de relevés"})
}

// LoadFleet construit la vue parc d'un dossier (ou des relevés chargés si dir est vide).
func (a *App) LoadFleet(dir, password string) (*FleetView, error) {
	var snaps []*snapshot.Snapshot
	var warns []string
	if dir != "" {
		snaps, _, warns = fleet.LoadDir(dir, password)
	} else {
		for _, s := range a.List() {
			l, _ := a.get(s.ID)
			snaps = append(snaps, l.snap)
		}
	}
	if len(snaps) == 0 {
		return nil, fmt.Errorf("aucun relevé lisible %s", strings.TrimSpace("dans "+dir))
	}
	f := fleet.Build(snaps, nil, 90, time.Now())
	a.mu.Lock()
	a.fleet = f
	a.mu.Unlock()
	return &FleetView{Fleet: f, Dir: dir, Warnings: warns}, nil
}

// LoadDemoFleet construit un parc de démonstration.
func (a *App) LoadDemoFleet() *FleetView {
	f := fleet.Build(demo.Fleet(), nil, 90, time.Now())
	a.mu.Lock()
	a.fleet = f
	a.mu.Unlock()
	return &FleetView{Fleet: f, Dir: "(démonstration)"}
}

func (a *App) saveDialog(title, name, pattern string) (string, error) {
	p, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{Title: title, DefaultFilename: name,
		Filters: []wruntime.FileFilter{{DisplayName: pattern, Pattern: pattern}}})
	if err != nil || p == "" {
		return "", err
	}
	if ext := filepath.Ext(name); filepath.Ext(p) == "" {
		p += ext
	}
	return p, nil
}

func safe(n string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, n)
}

// SaveSnapshot enregistre un relevé en .releve (chiffré si password).
func (a *App) SaveSnapshot(id, password string) (string, error) {
	l, err := a.get(id)
	if err != nil {
		return "", err
	}
	name := safe(l.snap.Name()) + "_" + l.snap.CreatedAt.Local().Format("20060102-1504") + snapshot.Extension
	p, err := a.saveDialog("Enregistrer le relevé", name, "*.releve")
	if err != nil || p == "" {
		return "", err
	}
	if err := snapshot.WriteFile(p, l.snap, password); err != nil {
		if errors.Is(err, snapshot.ErrKeysNeedEncryption) {
			return "", errors.New("ce relevé contient des clés complètes : indiquez une phrase de passe pour le chiffrer")
		}
		return "", err
	}
	a.mu.Lock()
	l.path = p
	a.mu.Unlock()
	return p, nil
}

func write(p string, f func(*os.File) error) (string, error) {
	file, err := os.Create(p)
	if err != nil {
		return "", err
	}
	if err := f(file); err != nil {
		file.Close()
		return "", err
	}
	return p, file.Close()
}

// ExportSnapshot exporte un relevé (html, csv, xlsx).
func (a *App) ExportSnapshot(id, format string) (string, error) {
	l, err := a.get(id)
	if err != nil {
		return "", err
	}
	p, err := a.saveDialog("Exporter le relevé", safe(l.snap.Name())+"."+format, "*."+format)
	if err != nil || p == "" {
		return "", err
	}
	o := report.Options{}
	return write(p, func(f *os.File) error {
		switch format {
		case "html":
			return report.InventoryHTML(f, l.snap, o)
		case "csv":
			return report.CSV(f, report.FlatTable(l.snap, o))
		case "xlsx":
			return report.XLSX(f, report.InventoryTables(l.snap, o))
		}
		return fmt.Errorf("format inconnu %s", format)
	})
}

// ExportDiff exporte une comparaison.
func (a *App) ExportDiff(idA, idB string, opts diff.Options, format string) (string, error) {
	r, err := a.Compare(idA, idB, opts)
	if err != nil {
		return "", err
	}
	p, err := a.saveDialog("Exporter la comparaison", safe(r.A.Name+"_vs_"+r.B.Name)+"."+format, "*."+format)
	if err != nil || p == "" {
		return "", err
	}
	return write(p, func(f *os.File) error {
		switch format {
		case "html":
			return report.DiffHTML(f, r, report.Options{})
		case "csv":
			return report.CSV(f, report.DiffTable(r))
		case "xlsx":
			return report.XLSX(f, []report.Table{report.DiffTable(r)})
		}
		return fmt.Errorf("format inconnu %s", format)
	})
}

// ExportFleet exporte la dernière vue parc.
func (a *App) ExportFleet(format string) (string, error) {
	a.mu.Lock()
	f := a.fleet
	a.mu.Unlock()
	if f == nil {
		return "", errors.New("aucune vue parc chargée")
	}
	p, err := a.saveDialog("Exporter la vue parc", "parc."+format, "*."+format)
	if err != nil || p == "" {
		return "", err
	}
	return write(p, func(file *os.File) error {
		switch format {
		case "html":
			return report.FleetHTML(file, f, report.Options{})
		case "csv":
			return report.CSV(file, report.FleetTables(f)[0])
		case "xlsx":
			return report.XLSX(file, report.FleetTables(f))
		}
		return fmt.Errorf("format inconnu %s", format)
	})
}

// RelaunchElevated relance Relevé en administrateur (UAC) puis ferme l'instance courante.
func (a *App) RelaunchElevated() error {
	if err := relaunchElevated(); err != nil {
		return err
	}
	wruntime.Quit(a.ctx)
	return nil
}
