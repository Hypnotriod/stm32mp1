package resources

import _ "embed"

//go:embed style.css
var GtkStyleCss string

//go:embed go-icon-64x64.png
var GoIcon64x64 []byte
