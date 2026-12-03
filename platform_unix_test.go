//go:build darwin || linux

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// Tests of Unix-only behaviour, kept out of the Windows build (moved from
// popup_test.go, review_test.go and theme_test.go when Windows joined).

// A stranger's process given our old pid is never ended (it survives signal
// 0 — and isn't signalled SIGTERM).
func TestOnlyOurOwnPickerIsEnded(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	if endOwnPopup() {
		t.Error("no picker noted, but one was ended")
	}
	sleep := exec.Command("sleep", "30")
	if err := sleep.Start(); err != nil {
		t.Skip("no sleep")
	}
	t.Cleanup(func() { sleep.Process.Kill(); sleep.Wait() })
	os.MkdirAll(stateDir(), 0o700)
	os.WriteFile(popupFile(), []byte(strconv.Itoa(sleep.Process.Pid)), 0o600)
	if endOwnPopup() {
		t.Error("ended a process that isn't the picker")
	}
	if sleep.Process.Signal(syscall.Signal(0)) != nil {
		t.Error("the stranger was ended")
	}
}

// The kickoff prompt reaches the child even when this process moves on (and
// exits) straight after starting it.
func TestStartWithInputDeliversAllOfStdin(t *testing.T) {
	out := filepath.Join(t.TempDir(), "got")
	prompt := strings.Repeat("prompt text ", 4000) // ~48KB
	cmd := exec.Command("sh", "-c", "sleep 0.2; cat > "+out)
	if err := startWithInput(cmd, prompt); err != nil {
		t.Fatal(err)
	}
	// No waiting on the pipe's copy: the write is done already.
	_ = cmd.Wait()
	got, _ := os.ReadFile(out)
	if string(got) != prompt {
		t.Fatalf("child read %d of %d bytes", len(got), len(prompt))
	}
}

// XDG_CONFIG_HOME locates herdr's config the Unix way (a Windows port would
// follow herdr's own convention there, whatever it turns out to be).
func TestHerdrConfigPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	t.Setenv("HERDR_CONFIG_PATH", "") // registered, so both are restored after the test
	os.Unsetenv("HERDR_CONFIG_PATH")  //nolint:errcheck
	t.Setenv("XDG_CONFIG_HOME", "/x")
	if got := herdrConfigPath(); got != "/x/herdr/config.toml" {
		t.Errorf("got %q", got)
	}
	// set but empty still counts, as for herdr's env::var
	t.Setenv("XDG_CONFIG_HOME", "")
	if got := herdrConfigPath(); got != "herdr/config.toml" {
		t.Errorf("empty XDG_CONFIG_HOME: got %q", got)
	}
	os.Unsetenv("XDG_CONFIG_HOME") //nolint:errcheck
	if got := herdrConfigPath(); got != filepath.Join(home, ".config/herdr/config.toml") {
		t.Errorf("got %q", got)
	}
	t.Setenv("HERDR_CONFIG_PATH", "/y/c.toml")
	if got := herdrConfigPath(); got != "/y/c.toml" {
		t.Errorf("got %q", got)
	}
}
