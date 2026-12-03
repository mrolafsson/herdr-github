package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFlockWindows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tick.lock")
	lock, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := flock(lock, false); err != nil {
		t.Fatal(err)
	}
	// One tick at a time: a second handle can't take the lock non-blocking,
	// and letting go of the first hands it over.
	other, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if err := flock(other, false); err == nil {
		t.Fatal("a second non-blocking flock should fail while the lock is held")
	}
	funlock(lock)
	if err := flock(other, false); err != nil {
		t.Fatal(err)
	}
	funlock(other)
}

func TestProcessAliveWindows(t *testing.T) {
	if !processAlive(os.Getpid()) {
		t.Fatal("this process is alive")
	}
	if processAlive(1<<31 - 1) {
		t.Fatal("no process has this pid")
	}
}
