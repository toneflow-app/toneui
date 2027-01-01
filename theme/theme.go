// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// Theme implements fyne.Theme with toneui colors, typography, and radii.
type Theme struct {
	Light        bool
	FollowSystem bool
	Inter        bool
	// Palette is the ColorTheme ID; empty or unknown uses DefaultColorTheme.
	Palette string
}

// IsLight reports whether the theme shows its light colors when the system
// prefers preferred.
func (current Theme) IsLight(preferred fyne.ThemeVariant) bool {
	if lightOnly(current.Palette) {
		return true
	}
	if current.FollowSystem {
		return preferred != ftheme.VariantDark
	}
	return current.Light
}

func (current Theme) Color(name fyne.ThemeColorName, preferred fyne.ThemeVariant) color.Color {
	light := current.IsLight(preferred)

	variant := ftheme.VariantDark
	if light {
		variant = ftheme.VariantLight
	}

	if selected, ok := PaletteFor(current.Palette, light)[name]; ok {
		return selected
	}

	return ftheme.DefaultTheme().Color(name, variant)
}

func (current Theme) Font(style fyne.TextStyle) fyne.Resource {
	if current.Inter && !style.Monospace && !style.Symbol {
		return InterFont(style)
	}
	return ftheme.DefaultTheme().Font(style)
}

func (Theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return ftheme.DefaultTheme().Icon(name)
}

func (current Theme) Size(name fyne.ThemeSizeName) float32 {
	if skin, ok := lookupSkin(skinFor(current.Palette)); ok && skin.Size != nil {
		if value, handled := skin.Size(name); handled {
			return value
		}
	}
	switch name {
	case ftheme.SizeNameDialogRadius, ftheme.SizeNamePopupRadius:
		return tokens.RadiusSurfaceBase
	case ftheme.SizeNameSelectionRadius, ftheme.SizeNameInputRadius:
		return tokens.RadiusControlBase
	case ftheme.SizeNameSeparatorThickness:
		return 1
	case ftheme.SizeNamePadding:
		return 6
	}
	return ftheme.DefaultTheme().Size(name)
}
