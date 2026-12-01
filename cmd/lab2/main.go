//go:build cgo

package main

import (
	"fmt"
	"os"
	"path/filepath"

	webview "github.com/webview/webview_go"
)

func main() {
	if err := run(); err != nil {
		showStartupError(err)
		os.Exit(1)
	}
}

func run() error {
	backend := newIssuer(fileDirectory())
	view := webview.New(false)
	if view.Window() == nil {
		return fmt.Errorf("не удалось открыть окно. В Windows проверьте, что установлен Microsoft Edge WebView2 Runtime")
	}
	defer view.Destroy()

	view.SetTitle("Экзаменационные билеты · Аврора")
	view.SetSize(680, 480, webview.HintMin)
	view.SetSize(1100, 640, webview.HintNone)
	if err := view.Bind("loadCatalog", backend.catalog); err != nil {
		return err
	}
	if err := view.Bind("issueTicket", backend.issue); err != nil {
		return err
	}
	view.SetHtml(pageHTML(""))
	view.Run()
	return nil
}

func fileDirectory() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	dir := filepath.Dir(exe)
	if _, err := os.Stat(filepath.Join(dir, "students.xlsx")); err == nil {
		return dir
	}
	if _, err := os.Stat("students.xlsx"); err == nil {
		return "."
	}
	return dir
}
