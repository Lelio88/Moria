package main

import (
	"fmt"
	"syscall"
)

var (
	kernel32             = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleWindow = kernel32.NewProc("GetConsoleWindow")
	procAllocConsole     = kernel32.NewProc("AllocConsole")
)

// assurerConsole ouvre une console si le processus n'en a plus : lancé d'un double-clic,
// Ebitengine (paquet hideconsole) a libéré celle que Windows avait créée.
func assurerConsole() error {
	if h, _, _ := procGetConsoleWindow.Call(); h != 0 {
		return nil
	}
	if r, _, err := procAllocConsole.Call(); r == 0 {
		return fmt.Errorf("console : %w", err)
	}
	return nil
}
