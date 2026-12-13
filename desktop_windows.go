package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	user32              = syscall.NewLazyDLL("user32.dll")
	createMutex         = kernel32.NewProc("CreateMutexW")
	findWindow          = user32.NewProc("FindWindowW")
	isIconic            = user32.NewProc("IsIconic")
	isWindowVisible     = user32.NewProc("IsWindowVisible")
	showWindow          = user32.NewProc("ShowWindowAsync")
	setForegroundWindow = user32.NewProc("SetForegroundWindow")
)

func desktopMutex(profileDir string) (syscall.Handle, bool, error) {
	scope := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(profileDir))))
	name, err := syscall.UTF16PtrFromString(fmt.Sprintf(`Local\KazeMarketTrader-%x`, scope[:16]))
	if err != nil {
		return 0, false, err
	}
	handle, _, callErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if handle == 0 {
		return 0, false, callErr
	}
	return syscall.Handle(handle), callErr != syscall.ERROR_ALREADY_EXISTS, nil
}

func restoreDesktopWindow() bool {
	class, _ := syscall.UTF16PtrFromString("Chrome_WidgetWin_1")
	title, _ := syscall.UTF16PtrFromString("KazeMarket Trader")
	window, _, _ := findWindow.Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
	if window == 0 {
		return false
	}
	minimized, _, _ := isIconic.Call(window)
	visible, _, _ := isWindowVisible.Call(window)
	if minimized != 0 || visible == 0 {
		const restore = 9
		showWindow.Call(window, restore)
	}
	setForegroundWindow.Call(window)
	return true
}

// Keep the mutex handle open for the listener's lifetime. Retrying briefly lets
// a launch during the browser reconnect grace period take over after close.
func claimDesktopInstance(profileDir string) (func(), error) {
	deadline := time.Now().Add(8 * time.Second)
	for {
		handle, created, err := desktopMutex(profileDir)
		if err != nil {
			return nil, err
		}
		if created {
			return func() { syscall.CloseHandle(handle) }, nil
		}
		syscall.CloseHandle(handle)
		if restoreDesktopWindow() || time.Now().After(deadline) {
			return nil, nil
		}
		time.Sleep(120 * time.Millisecond)
	}
}

func reportError(s string) {
	p, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("KazeMarket Trader")
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 16)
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
