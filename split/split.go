// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package split applies local split-divider overrides without replacing native resizing behavior.
package split

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/theme"
)

// WithHiddenDivider keeps native resizing while hiding the divider artwork.
func WithHiddenDivider(s *container.Split) fyne.CanvasObject {
	s.Leading = container.NewThemeOverride(s.Leading, theme.AppTheme{})
	s.Trailing = container.NewThemeOverride(s.Trailing, theme.AppTheme{})
	return container.NewThemeOverride(s, invisibleDividerTheme{})
}

type invisibleDividerTheme struct{ theme.AppTheme }

func (current invisibleDividerTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case ftheme.ColorNameForeground, ftheme.ColorNameShadow, ftheme.ColorNameHover:
		return color.Transparent
	default:
		return current.AppTheme.Color(name, variant)
	}
}
