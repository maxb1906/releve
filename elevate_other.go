//go:build !windows

package main

import "errors"

func relaunchElevated() error { return errors.New("élévation disponible uniquement sous Windows") }
