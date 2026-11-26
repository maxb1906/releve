//go:build windows

package cli

import (
	"os"

	"golang.org/x/sys/windows"
)

// AttachParentConsole rattache le binaire GUI (sous-système windows) à la console
// du parent pour que la CLI affiche sa sortie. Sans effet si la sortie est déjà redirigée.
func AttachParentConsole() {
	h, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE)
	if err == nil && h != 0 && h != windows.InvalidHandle {
		return // sortie redirigée (fichier, tube, tâche planifiée) : rien à faire
	}
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")
	const attachParentProcess = ^uintptr(0)
	if r, _, _ := proc.Call(attachParentProcess); r == 0 {
		return
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = f, f
		Stdout, Stderr = f, f
		os.Stdout.WriteString("\r\n")
	}
}
