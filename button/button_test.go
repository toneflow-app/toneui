// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package button_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/theme"
)

type spyDecorator struct {
	refreshed int
}

func (s *spyDecorator) Objects() []fyne.CanvasObject            { return nil }
func (s *spyDecorator) Layout(fyne.Size)                        {}
func (s *spyDecorator) Refresh(*button.Button, *canvas.Rectangle) { s.refreshed++ }

func TestButtonDecoratorHook(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	const customSkin theme.SkinID = "spy-skin"
	spy := &spyDecorator{}
	button.RegisterDecorator(customSkin, func(*button.Button) button.Decorator { return spy })
	defer button.RegisterDecorator(customSkin, nil)

	theme.RegisterColorTheme(theme.ColorTheme{
		ID:   "spy-theme",
		Name: "Spy",
		Skin: customSkin,
		Dark: theme.PaletteSeed{Dark: true, Background: 0x111111, Foreground: 0xffffff, Accent: 0xff5500},
	})
	app.Settings().SetTheme(theme.Theme{Palette: "spy-theme"})

	b := button.New("Action", nil)
	_ = test.WidgetRenderer(b)
	if spy.refreshed == 0 {
		t.Fatal("expected registered button decorator to be refreshed")
	}
}
