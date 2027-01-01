// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	ftheme "fyne.io/fyne/v2/theme"
)

type chromeTheme struct{ textSize float32 }

// DarkChromeTheme lets custom skins override text and highlight colors inside
// dark chrome surfaces (such as modal title bars or footers), at textSize when
// above 0. Flat themes keep their own colors.
func DarkChromeTheme(textSize float32) fyne.Theme { return chromeTheme{textSize: textSize} }

func (chromeTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	current := fyne.CurrentApp().Settings().Theme()
	if skin, ok := lookupSkin(CurrentSkin()); ok && skin.DarkChromeColor != nil {
		if c, handled := skin.DarkChromeColor(current, name, variant); handled {
			return c
		}
	}
	return current.Color(name, variant)
}

func (chromeTheme) Font(style fyne.TextStyle) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Font(style)
}

func (chromeTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return fyne.CurrentApp().Settings().Theme().Icon(name)
}

func (current chromeTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameText && current.textSize > 0 {
		return current.textSize
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
