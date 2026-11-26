//go:build !windows

package main

// assurerConsole : hors Windows, le mode terminal suppose un terminal déjà ouvert.
func assurerConsole() error { return nil }
