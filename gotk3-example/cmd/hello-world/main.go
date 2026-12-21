package main

import (
	"fmt"
	"gotk3-example/resources"
	"os"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"
)

func main() {
	gtk.Init(&os.Args)
	window, _ := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	window.SetTitle("Gotk3 Example")
	window.Connect("destroy", func() {
		gtk.MainQuit()
	})

	cssProvider, _ := gtk.CssProviderNew()
	cssProvider.LoadFromData(resources.GtkStyleCss)
	gtk.AddProviderForScreen(window.GetScreen(), cssProvider, gtk.STYLE_PROVIDER_PRIORITY_USER)

	box, _ := gtk.BoxNew(gtk.ORIENTATION_VERTICAL, 10)
	box.SetVAlign(gtk.ALIGN_CENTER)

	iconLoader, _ := gdk.PixbufLoaderNew()
	iconLoader.Write(resources.GoIcon64x64)
	iconLoader.Close()
	iconPixBuff, _ := iconLoader.GetPixbuf()
	icon, _ := gtk.ImageNewFromPixbuf(iconPixBuff)

	button, _ := gtk.ButtonNewWithLabel("Hello, Gotk3!")
	button.SetHAlign(gtk.ALIGN_CENTER)
	button.Connect("clicked", func() {
		fmt.Println("Hello, Gotk3!")
		gtk.MainQuit()
	})

	box.Add(icon)
	box.Add(button)

	window.Add(box)
	window.SetDefaultSize(300, 200)
	window.ShowAll()

	gtk.Main()
}
