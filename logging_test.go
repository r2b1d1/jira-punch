package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTruncateForLog(t *testing.T) {
	short := []byte("small body")
	if got := truncateForLog(short); got != "small body" {
		t.Errorf("short body changed: %q", got)
	}
	long := []byte(strings.Repeat("x", maxLoggedBody+100))
	got := truncateForLog(long)
	if strings.Count(got, "x") != maxLoggedBody || !strings.Contains(got, "truncated") {
		t.Errorf("long body not truncated correctly: len=%d", len(got))
	}
}

func TestOpenLogFileIsPrivate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "jira-punch")
	f, path, err := openLogFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if runtime.GOOS == "windows" {
		return // POSIX permission bits aren't meaningful there
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("log file mode = %v, want 0600", info.Mode().Perm())
	}
	if info, _ := os.Stat(dir); info.Mode().Perm() != 0o700 {
		t.Errorf("log dir mode = %v, want 0700", info.Mode().Perm())
	}
}

func TestOpenLogFileRotatesLargeLog(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, logFileName)
	if err := os.WriteFile(path, make([]byte, maxLogSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	f, _, err := openLogFile(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Errorf("new log should be empty after rotation: %v %v", info, err)
	}
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Errorf("previous log should be kept as .1: %v", err)
	}
}
