//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// relaunchElevated relance le binaire avec le verbe « runas » (invite UAC).
func relaunchElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}
