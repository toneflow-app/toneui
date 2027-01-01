// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
)

// DefaultColorTheme is the default built-in palette ID, used for unknown themes.
const DefaultColorTheme = "default"

// ColorTheme is a selectable set of interface colors with dark and light variants.
type ColorTheme struct {
	ID   string
	Name string
	// LightOnly themes show their light colors in every appearance mode.
	LightOnly bool
	// Skin identifies how components draw in this theme; SkinFlat is the default.
	Skin  SkinID
	Dark  PaletteSeed
	Light PaletteSeed
}

var (
	themesMu      sync.RWMutex
	colorThemes   []ColorTheme
	colorPalettes = map[string][2]map[fyne.ThemeColorName]color.Color{}
)

func init() {
	for _, entry := range builtinColorThemes() {
		registerColorThemeLocked(entry)
	}
}

func registerColorThemeLocked(entry ColorTheme) {
	colorPalettes[entry.ID] = [2]map[fyne.ThemeColorName]color.Color{
		entry.Dark.Colors(),
		entry.Light.Colors(),
	}
	for i, existing := range colorThemes {
		if existing.ID == entry.ID {
			colorThemes[i] = entry
			return
		}
	}
	colorThemes = append(colorThemes, entry)
}

// RegisterColorTheme registers a new color theme or replaces an existing one
// with the same ID. Safe for concurrent use.
func RegisterColorTheme(entry ColorTheme) {
	themesMu.Lock()
	defer themesMu.Unlock()
	registerColorThemeLocked(entry)
}

// ColorThemes returns a copy of all registered color themes in registration order.
func ColorThemes() []ColorTheme {
	themesMu.RLock()
	defer themesMu.RUnlock()
	out := make([]ColorTheme, len(colorThemes))
	copy(out, colorThemes)
	return out
}

// LookupColorTheme returns the registered theme matching id, if present.
func LookupColorTheme(id string) (ColorTheme, bool) {
	themesMu.RLock()
	defer themesMu.RUnlock()
	for _, entry := range colorThemes {
		if entry.ID == id {
			return entry, true
		}
	}
	return ColorTheme{}, false
}

func skinFor(id string) SkinID {
	entry, ok := LookupColorTheme(id)
	if !ok {
		return SkinFlat
	}
	return entry.Skin
}

func lightOnly(id string) bool {
	entry, ok := LookupColorTheme(id)
	if !ok {
		return false
	}
	return entry.LightOnly
}

// PaletteFor returns the resolved colors of theme id, or DefaultColorTheme,
// for the requested variant.
func PaletteFor(id string, light bool) map[fyne.ThemeColorName]color.Color {
	themesMu.RLock()
	palettes, ok := colorPalettes[id]
	if !ok {
		palettes = colorPalettes[DefaultColorTheme]
	}
	themesMu.RUnlock()
	if light {
		return palettes[1]
	}
	return palettes[0]
}

// PaletteColor resolves name in theme id's variant, useful for previews of a
// theme that is not currently applied.
func PaletteColor(id string, light bool, name fyne.ThemeColorName) color.Color {
	return PaletteFor(id, light)[name]
}
