package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// Windows: the browser through the shell (rundll32 can't be told apart from
// a missing handler, so cmd's start is only trusted to launch), the clipboard
// through clip.exe.

// helperWait bounds the clipboard helper, which runs while the picker waits.
const helperWait = 5 * time.Second

// openBrowser hands the URL to the shell, which opens it in the default
// browser. `cmd /c start` ends at once whether or not a browser took it, so
// unlike xdg-open it can't be checked: a start failure is reported, the rest
// is taken as the browser opening. start is a cmd builtin, so it needs cmd,
// and an empty title keeps a quoted URL from being taken as the window title.
func openBrowser(u string) error {
	return exec.Command("cmd", "/c", "start", "", u).Run()
}

func copyLocal(s string) error {
	ctx, cancel := context.WithTimeout(context.Background(), helperWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, "clip.exe")
	cmd.Stdin = strings.NewReader(s)
	return cmd.Run()
}

// remoteSession: a browser opened from an SSH session here wouldn't be in
// front of you (a desktop of the machine's own would be).
func remoteSession() bool { return overSSH() }

// jobCmd: on Windows an app job starts as is, detached from its starter.
func jobCmd(self string, args []string, logPath string) *exec.Cmd { return nil }

// detach starts cmd unbound from its starter's console: a new process group
// keeps the console's Ctrl-C from reaching it, DETACHED_PROCESS keeps a
// consoleless starter from passing one on. Windows has no setsid.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.DETACHED_PROCESS,
	}
}

// processAlive says whether a process is still running: the handle stays
// queryable until the last one closes, so the exit code is the tell (259 is
// STILL_ACTIVE).
func processAlive(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == 259
}

// flock takes the file's exclusive lock (LockFileEx, on the whole file);
// block says wait for it rather than fail while another tick holds it.
func flock(f *os.File, block bool) error {
	flags := uint32(windows.LOCKFILE_EXCLUSIVE_LOCK)
	if !block {
		flags |= windows.LOCKFILE_FAIL_IMMEDIATELY
	}
	ol := &windows.Overlapped{}
	return windows.LockFileEx(windows.Handle(f.Fd()), flags, 0, 0, 0xFFFFFFFF, ol)
}

func funlock(f *os.File) {
	_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 0, 0xFFFFFFFF, &windows.Overlapped{})
}
