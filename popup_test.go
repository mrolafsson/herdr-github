package main

import (
	"os"
	"strconv"
	"testing"
)

func TestThePickerNotesItself(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	forget := notePopup()
	data, _ := os.ReadFile(popupFile())
	if string(data) != strconv.Itoa(os.Getpid()) {
		t.Fatalf("noted %q", data)
	}
	// A newer picker took over: this one leaving mustn't forget it.
	os.WriteFile(popupFile(), []byte("999999"), 0o600)
	forget()
	if data, _ := os.ReadFile(popupFile()); string(data) != "999999" {
		t.Errorf("forgot the newer picker: %q", data)
	}
}
