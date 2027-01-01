// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"embed"

	"fyne.io/fyne/v2"
)

// Inter's unmodified font files are distributed under their bundled SIL OFL 1.1 license.
//
//go:embed fonts/inter/*.ttf
var interFiles embed.FS

var interFonts = map[fyne.TextStyle]fyne.Resource{
	{}:                           interResource("Inter-Regular.ttf"),
	{Bold: true}:                 interResource("Inter-Bold.ttf"),
	{Italic: true}:               interResource("Inter-Italic.ttf"),
	{Bold: true, Italic: true}:   interResource("Inter-BoldItalic.ttf"),
}

func interResource(name string) fyne.Resource {
	data, err := interFiles.ReadFile("fonts/inter/" + name)
	if err != nil {
		panic(err) // All paths are verified at build time by go:embed.
	}
	return fyne.NewStaticResource(name, data)
}

// InterRegular returns the embedded regular Inter OpenType font bytes.
func InterRegular() []byte { return interFonts[fyne.TextStyle{}].Content() }

// InterFont returns the embedded Inter resource matching style.
func InterFont(style fyne.TextStyle) fyne.Resource {
	return interFonts[fyne.TextStyle{
		Bold:   style.Bold,
		Italic: style.Italic,
	}]
}
