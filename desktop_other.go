//go:build !windows

package main

import "fmt"

func desktop(string) error { return fmt.Errorf("Windows only") }
func reportError(s string) { fmt.Println(s) }
