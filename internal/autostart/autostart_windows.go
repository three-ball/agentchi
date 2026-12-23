//go:build windows

// Package autostart starts Agentchi when the user signs in, through the per-user Run registry key (the same value the
// installer's "Start with Windows" writes).
package autostart

import (
	"errors"
	"os"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
	name   = "Agentchi"
)

// Path is the registry key, under HKCU.
func Path() string { return runKey }

// Enabled reports whether the value exists.
func Enabled(path string) bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	return err == nil && v != ""
}

// Set switches starting at sign-in on (running exe) or off.
func Set(path, exe string, on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	return k.SetStringValue(name, `"`+exe+`"`)
}

// Exe is the program to start.
func Exe() string {
	exe, err := os.Executable()
	if err != nil {
		return "agentchi.exe"
	}
	return exe
}
