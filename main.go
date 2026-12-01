// Relevé : un seul binaire. Sans argument, interface graphique Wails ;
// avec arguments, ligne de commande (snapshot, diff, report, focus, fleet…).
package main

import (
	"embed"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/maxb1906/releve/internal/cli"
	"github.com/maxb1906/releve/internal/suitemode"
	"github.com/maxb1906/socle/v2/suite"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// Mode suite (console Géomètre) : jamais d'interface ; les événements vont
	// dans les poignées héritées, sans rattachement à une console.
	if suite.IsSuiteCommand(os.Args[1:]) {
		os.Exit(suite.Main(os.Args[2:], suitemode.Tool{}, os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 {
		cli.AttachParentConsole()
		os.Exit(cli.Run(os.Args[1:]))
	}
	app := NewApp()
	err := wails.Run(&options.App{
		Title:     "Relevé",
		Width:     1320,
		Height:    860,
		MinWidth:  960,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 246, G: 247, B: 249, A: 1},
		OnStartup:        app.startup,
		Bind:             []interface{}{app},
		Windows: &windows.Options{
			Theme: windows.SystemDefault,
		},
	})
	if err != nil {
		println("Erreur :", err.Error())
		os.Exit(1)
	}
}
