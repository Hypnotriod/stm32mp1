package main

import (
	"flag"
	"gotk3-example/resources"

	webview "github.com/Hypnotriod/webview_go"
)

func main() {
	url := flag.String("url", "http://127.0.0.1", "url to open")
	width := flag.Int("width", 640, "application window width")
	height := flag.Int("height", 384, "application window height")
	flag.Parse()

	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(*url)
	w.SetSize(*width, *height, webview.HintNone)
	w.SetGtkStyle(resources.GtkStyleCss)
	w.Navigate(*url)
	w.Run()
}
