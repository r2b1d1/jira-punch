package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

const (
	logFileName = "jira-punch.log"
	// The log is rotated once at startup when it exceeds this size, keeping
	// a single previous generation, so it can't grow without bound.
	maxLogSize = 1 << 20
	// Request/response bodies are only logged up to this many bytes: enough
	// to see why Jira rejected something, without dumping whole payloads
	// (worklog text, user details) into a file on disk.
	maxLoggedBody = 512
)

// bestEffortWriter writes to every underlying writer independently, unlike
// io.MultiWriter, which aborts on the first writer that errors. That matters
// here because a Windows GUI binary (no -windowsconsole) has no valid stdout
// handle, so writing to it fails immediately — with io.MultiWriter that
// would silently prevent the log file from ever being written to as well.
type bestEffortWriter struct {
	writers []io.Writer
}

func (w *bestEffortWriter) Write(p []byte) (int, error) {
	for _, dst := range w.writers {
		_, _ = dst.Write(p)
	}
	return len(p), nil
}

// logDirectory is the per-user directory holding the log file (for example
// %AppData%\jira-punch on Windows, ~/.config/jira-punch on Linux).
func logDirectory() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "jira-punch"), nil
}

// openLogFile opens (creating if needed) the log file inside dir, readable
// by the current user only, rotating it first if it has grown too large.
func openLogFile(dir string) (*os.File, string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, "", err
	}
	logPath := filepath.Join(dir, logFileName)
	if info, err := os.Stat(logPath); err == nil && info.Size() > maxLogSize {
		_ = os.Rename(logPath, logPath+".1")
	}
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	return f, logPath, err
}

// truncateForLog renders a body for logging, cut to maxLoggedBody bytes.
func truncateForLog(body []byte) string {
	if len(body) <= maxLoggedBody {
		return string(body)
	}
	return fmt.Sprintf("%s...[truncated, %d bytes total]", body[:maxLoggedBody], len(body))
}

// setupFileLogging makes log.Printf also write to the per-user log file, so
// backend logs (e.g. Jira API errors) are visible even when there's no
// console to print to.
func setupFileLogging() (closer func()) {
	dir, err := logDirectory()
	if err != nil {
		log.Printf("no log directory available, logging to stdout only: %v", err)
		return func() {}
	}
	f, logPath, err := openLogFile(dir)
	if err != nil {
		log.Printf("failed to open log file in %s: %v", dir, err)
		return func() {}
	}

	log.SetOutput(&bestEffortWriter{writers: []io.Writer{os.Stdout, f}})
	log.Printf("=== jira-punch started, logging to %s ===", logPath)
	return func() { _ = f.Close() }
}
