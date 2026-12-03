//go:build darwin || linux

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// The Unix half of the platform layer: what darwin and linux share, kept out
// of platform_windows.go.

// detach starts cmd in a session of its own, so it outlives its starter (the
// service ends whatever a command leaves behind, its session included).
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// processAlive says whether a process is still running.
func processAlive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// flock takes the file's exclusive lock; block says wait for it rather than
// fail while another tick holds it.
func flock(f *os.File, block bool) error {
	how := syscall.LOCK_EX
	if !block {
		how |= syscall.LOCK_NB
	}
	return syscall.Flock(int(f.Fd()), how)
}

func funlock(f *os.File) {
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
