package main

import (
	"fmt"

	webview "github.com/webview/webview_go"
)

type Window struct {
	webview     webview.WebView
	width       int
	heigth      int
	title       string
	frontendUrl string
}

func (w *Window) CreateWindow(title string, frontendUrl string, width int, heigth int) {
	fmt.Printf("Creating window(%dx%d) to: %s", width, heigth, frontendUrl)

	// Create WebView window
	debug := true

	w.title = title
	w.width = width
	w.heigth = heigth
	w.frontendUrl = frontendUrl

	w.webview = webview.New(debug)

	defer w.webview.Destroy()

	w.webview.SetTitle(title)
	w.webview.SetSize(width, heigth, webview.HintNone)

	w.webview.Navigate(frontendUrl)

	exposeGolangToJs(w)

	w.webview.Run()
}

func (w *Window) Bind(name string, f interface{}) error {
	return w.webview.Bind(name, f)
}
