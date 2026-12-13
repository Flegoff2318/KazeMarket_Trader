//go:build !windows

package main

import "fmt"

func desktop(string, *desktopSession) error { return fmt.Errorf("Windows only") }
func reportError(s string)                  { fmt.Println(s) }
func claimDesktopInstance(string) (func(), error) {
	return func() {}, nil
}
