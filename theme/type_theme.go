// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	ftheme "fyne.io/fyne/v2/theme"
)

// TypeTheme overrides text size locally while delegating other properties
// to the application theme.
type TypeTheme struct{ SizeValue float32 }

func (current TypeTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameText {
		return current.SizeValue
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}

func (TypeTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return fyne.CurrentApp().Settings().Theme().Color(name, variant)
}

func (TypeTheme) Font(style fyne.TextStyle) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Font(style)
}

func (TypeTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Icon(name)
}
