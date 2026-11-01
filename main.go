package main

import (
	"embed"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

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

// setupFileLogging makes log.Printf also write to "jira-punch.log" next to
// the executable, so backend logs (e.g. Jira API errors) are visible even
// when there's no console to print to.
func setupFileLogging() (closer func()) {
	exePath, err := os.Executable()
	dir := "."
	if err == nil {
		dir = filepath.Dir(exePath)
	}
	logPath := filepath.Join(dir, "jira-punch.log")

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Printf("failed to open log file %s: %v", logPath, err)
		return func() {}
	}

	log.SetOutput(&bestEffortWriter{writers: []io.Writer{os.Stdout, f}})
	log.Printf("=== jira-punch started, logging to %s ===", logPath)
	return func() { _ = f.Close() }
}

func main() {
	closeLog := setupFileLogging()
	defer closeLog()

	// Create an instance of the app structure
	app := NewApp()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "Jira Punch",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
