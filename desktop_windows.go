package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

func reportError(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("KazeMarket Trader")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 16)
}
func desktop(u string, session *desktopSession) error {
	var browser string
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if root == "" {
			continue
		}
		p := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		if _, e := os.Stat(p); e == nil {
			browser = p
			break
		}
	}
	if browser == "" {
		return fmt.Errorf("This desktop edition requires Microsoft Edge.")
	}
	profile, e := os.MkdirTemp("", "KazeMarketDesktop-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(profile)
	cmd := exec.Command(browser, "--app="+u, "--user-data-dir="+profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--window-size=1440,900")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("Could not start Microsoft Edge: %w", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	// A browser process can hand off the launch before its window loads.
	if !session.wait(45*time.Second, 5*time.Second) {
		select {
		case err := <-exited:
			if err != nil {
				return fmt.Errorf("Microsoft Edge exited before loading KazeMarket Trader: %w", err)
			}
		default:
		}
		return fmt.Errorf("Microsoft Edge did not load KazeMarket Trader. Close the app window and try again.")
	}
	return nil
}
