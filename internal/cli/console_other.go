//go:build !windows

package cli

// AttachParentConsole est sans objet hors Windows.
func AttachParentConsole() {}
