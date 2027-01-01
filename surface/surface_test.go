// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package surface_test

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2/test"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

func TestRowSurfaceStates(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	for _, light := range []bool{false, true} {
		app.Settings().SetTheme(theme.Theme{Light: light})
		s := surface.NewRow()
		if s.Background.CornerRadius != tokens.RadiusCard() || s.Focus.CornerRadius != tokens.RadiusSmall() {
			t.Fatal("row surface does not use shared radius scale")
		}
		s.Apply(surface.RowState{})
		if s.Background.FillColor != color.Transparent || s.Background.StrokeWidth != 0 || s.Focus.StrokeWidth != 0 {
			t.Fatal("resting row is not transparent")
		}
		s.Apply(surface.RowState{Selected: true, Hovered: true})
		if s.Background.FillColor != ftheme.Color(ftheme.ColorNameSelection) || s.Background.StrokeWidth != tokens.StrokeHairline {
			t.Fatal("selected row does not use selection surface and outline")
		}
		s.Apply(surface.RowState{Hovered: true})
		if s.Background.FillColor != ftheme.Color(ftheme.ColorNameHover) || s.Background.StrokeWidth != 0 {
			t.Fatal("hovered row does not use hover fill")
		}
		s.Apply(surface.RowState{Hovered: true, Focused: true, Disabled: true})
		if s.Background.FillColor != color.Transparent || s.Focus.StrokeWidth != 0 {
			t.Fatal("disabled row shows hover or focus")
		}
		s.Apply(surface.RowState{Focused: true, Alternate: true})
		if s.Background.FillColor != ftheme.Color(theme.RowAlternateColor) || s.Focus.StrokeColor != ftheme.Color(ftheme.ColorNameFocus) {
			t.Fatal("focused alternate row lost stripe or focus ring")
		}
	}
}
