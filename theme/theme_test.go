// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme_test

import (
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/colorutil"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
	"golang.org/x/image/font/sfnt"
)

func luminance(value color.Color) float64 {
	nrgba := color.NRGBAModel.Convert(value).(color.NRGBA)
	channel := func(c uint8) float64 {
		v := float64(c) / 255
		if v <= .03928 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*channel(nrgba.R) + .7152*channel(nrgba.G) + .0722*channel(nrgba.B)
}

func contrast(a, b color.Color) float64 {
	light, dark := luminance(a), luminance(b)
	if light < dark {
		light, dark = dark, light
	}
	return (light + .05) / (dark + .05)
}

func TestBuiltinColorThemeCount(t *testing.T) {
	themes := theme.ColorThemes()
	if len(themes) != 9 {
		t.Fatalf("got %d built-in themes, want 9", len(themes))
	}
	for _, id := range []string{"synapseq", "glass"} {
		if _, ok := theme.LookupColorTheme(id); ok {
			t.Errorf("proprietary theme %q should not be built into toneui", id)
		}
	}
}

func TestColorThemesKeepTextLegible(t *testing.T) {
	checks := []struct {
		text, surface fyne.ThemeColorName
		minimum       float64
	}{
		{ftheme.ColorNameForeground, ftheme.ColorNameBackground, 4.5},
		{ftheme.ColorNameForeground, theme.PrimaryPanelColor, 4.5},
		{ftheme.ColorNameForeground, ftheme.ColorNameButton, 4.5},
		{ftheme.ColorNamePlaceHolder, theme.PrimaryPanelColor, 3},
		{ftheme.ColorNameForegroundOnPrimary, ftheme.ColorNamePrimary, 3},
	}
	for _, colorTheme := range theme.ColorThemes() {
		if colorTheme.ID == theme.DefaultColorTheme {
			continue
		}
		for _, light := range []bool{false, true} {
			palette := theme.PaletteFor(colorTheme.ID, light)
			for _, check := range checks {
				if got := contrast(palette[check.text], palette[check.surface]); got < check.minimum {
					t.Errorf("%s light=%v: %s on %s contrast %.2f, want %.1f", colorTheme.ID, light, check.text, check.surface, got, check.minimum)
				}
			}
		}
	}
}

func TestLightSliderTracksHaveVisibleContrast(t *testing.T) {
	for _, colorTheme := range theme.ColorThemes() {
		palette := theme.PaletteFor(colorTheme.ID, true)
		got := contrast(palette[theme.SliderTrackColor], palette[ftheme.ColorNameInputBackground])
		if got < 3 {
			t.Errorf("%s light slider track contrast %.2f, want at least 3", colorTheme.ID, got)
		}
	}
}

func TestLightControlBordersSeparateControlsFromSurfaces(t *testing.T) {
	for _, colorTheme := range theme.ColorThemes() {
		palette := theme.PaletteFor(colorTheme.ID, true)
		got := contrast(palette[theme.ControlBorderColor], palette[ftheme.ColorNameInputBackground])
		if got < 1.2 {
			t.Errorf("%s light control border contrast %.2f, want at least 1.2", colorTheme.ID, got)
		}
	}
}

func TestDarkControlBordersStaySubtleButVisible(t *testing.T) {
	for _, colorTheme := range theme.ColorThemes() {
		palette := theme.PaletteFor(colorTheme.ID, false)
		got := contrast(palette[theme.ControlBorderColor], palette[ftheme.ColorNameInputBackground])
		if got < 1.15 {
			t.Errorf("%s dark control border contrast %.2f, want at least 1.15", colorTheme.ID, got)
		}
	}
}

func TestSystemThemeVariantAndFallback(t *testing.T) {
	for _, tc := range []struct {
		variant fyne.ThemeVariant
		light   bool
	}{{ftheme.VariantDark, false}, {ftheme.VariantLight, true}, {fyne.ThemeVariant(99), true}} {
		actual := (theme.Theme{FollowSystem: true}).Color(ftheme.ColorNameBackground, tc.variant)
		expected := (theme.Theme{Light: tc.light}).Color(ftheme.ColorNameBackground, tc.variant)
		if actual != expected {
			t.Fatal("system variant/fallback mismatch", tc.variant)
		}
	}
	for _, light := range []bool{false, true} {
		if (theme.Theme{Light: light}).Color(ftheme.ColorNameBackground, ftheme.VariantDark) != (theme.Theme{Light: light}).Color(ftheme.ColorNameBackground, ftheme.VariantLight) {
			t.Fatal("explicit mode followed system")
		}
	}
}

func TestHyperlinkColorsFollowTheAccents(t *testing.T) {
	for _, tc := range []struct {
		light    bool
		colorHex uint32
	}{{light: false, colorHex: 0xf89a63}, {light: true, colorHex: 0x0f5aa3}} {
		actual := (theme.Theme{Light: tc.light}).Color(ftheme.ColorNameHyperlink, ftheme.VariantDark)
		if actual != colorutil.RGB(tc.colorHex) {
			t.Fatalf("hyperlink color for light=%t is %v, want %v", tc.light, actual, colorutil.RGB(tc.colorHex))
		}
	}
}

func TestInterFonts(t *testing.T) {
	for _, style := range []fyne.TextStyle{{}, {Bold: true}, {Italic: true}, {Bold: true, Italic: true}} {
		resource := (theme.Theme{Inter: true}).Font(style)
		if _, err := sfnt.Parse(resource.Content()); err != nil {
			t.Fatalf("invalid embedded font %s: %v", resource.Name(), err)
		}
	}
	for _, style := range []fyne.TextStyle{{Monospace: true}, {Symbol: true}} {
		if (theme.Theme{Inter: true}).Font(style) != ftheme.DefaultTheme().Font(style) {
			t.Fatal("Inter replaced a monospace or symbol font")
		}
	}
}

func TestRegisterCustomThemeAndSkinHooks(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	const customToken fyne.ThemeColorName = "testCustomToken"
	const customSkinID theme.SkinID = "test-square-skin"

	theme.RegisterSkin(theme.Skin{
		ID: customSkinID,
		Radius: func(flat float32) float32 {
			return min(flat, 2)
		},
	})
	theme.RegisterColorTheme(theme.ColorTheme{
		ID:        "test-custom",
		Name:      "Test Custom",
		LightOnly: true,
		Skin:      customSkinID,
		Light: theme.PaletteSeed{
			Background:   0xffffff,
			PrimaryPanel: 0xf5f5f5,
			Panel:        0xeeeeee,
			Control:      0xffffff,
			Border:       0xcccccc,
			Separator:    0xcccccc,
			Foreground:   0x111111,
			Secondary:    0x666666,
			Accent:       0x0055ff,
			OnAccent:     0xffffff,
			Customize: func(_ theme.PaletteSeed, _ uint32, colors map[fyne.ThemeColorName]color.Color) {
				colors[customToken] = colorutil.RGB(0x123456)
			},
		},
	})

	customTheme := theme.Theme{Palette: "test-custom", Light: false}
	app.Settings().SetTheme(customTheme)

	if !customTheme.IsLight(ftheme.VariantDark) {
		t.Fatal("LightOnly theme did not force light mode")
	}
	if tokens.RadiusSurface() != 2 {
		t.Fatalf("custom skin radius = %v, want 2", tokens.RadiusSurface())
	}
	if got := customTheme.Color(customToken, ftheme.VariantLight); got != colorutil.RGB(0x123456) {
		t.Fatalf("custom token = %v, want %v", got, colorutil.RGB(0x123456))
	}

	app.Settings().SetTheme(theme.Theme{Palette: theme.DefaultColorTheme})
	if tokens.RadiusSurface() != tokens.RadiusSurfaceBase {
		t.Fatalf("default flat radius = %v, want %v", tokens.RadiusSurface(), tokens.RadiusSurfaceBase)
	}
}
