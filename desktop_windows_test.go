package main

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestDesktopInstanceIsExclusiveByProfile(t *testing.T) {
	dir := t.TempDir()
	release, err := claimDesktopInstance(dir)
	if err != nil || release == nil {
		t.Fatalf("first launch did not acquire the instance: %v", err)
	}
	t.Cleanup(func() {
		if release != nil {
			release()
		}
	})

	same, created, err := desktopMutex(dir)
	if err != nil {
		t.Fatal(err)
	}
	syscall.CloseHandle(same)
	if created {
		t.Fatal("a second process could register the same profile")
	}

	otherRelease, err := claimDesktopInstance(filepath.Join(dir, "other"))
	if err != nil || otherRelease == nil {
		t.Fatalf("a separate profile could not start: %v", err)
	}
	otherRelease()

	release()
	release = nil
	fresh, err := claimDesktopInstance(dir)
	if err != nil || fresh == nil {
		t.Fatalf("the profile could not restart after exit: %v", err)
	}
	fresh()
}
