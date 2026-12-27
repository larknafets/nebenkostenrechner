package web

import (
	_ "embed"
	"html/template"
)

// vorbelegungJS is the reading form's copy of store.VorbelegterMonat, kept in its
// own file so vorbelegung_test.go can run it under Node.
//
//go:embed templates/vorbelegung.js
var vorbelegungJS string

func vorbelegungScript() template.JS { return template.JS(vorbelegungJS) }
