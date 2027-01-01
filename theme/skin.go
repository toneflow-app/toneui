// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// SkinID identifies a component rendering style beyond theme colors.
// The empty string is the built-in flat skin.
type SkinID string

// SkinFlat is the default flat, rounded component style.
const SkinFlat SkinID = ""

// Skin defines optional theme-level customization hooks for custom skins
// registered outside toneui.
type Skin struct {
	ID SkinID
	// Radius transforms the default flat corner radius scale.
	Radius func(flat float32) float32
	// Size overrides Fyne ThemeSizeName values when ok is true.
	Size func(name fyne.ThemeSizeName) (float32, bool)
	// NeedleColor resolves the playback/timeline needle color.
	NeedleColor func() color.Color
	// DarkChromeColor resolves colors inside DarkChromeTheme surfaces.
	DarkChromeColor func(current fyne.Theme, name fyne.ThemeColorName, variant fyne.ThemeVariant) (color.Color, bool)
}

var (
	skinsMu sync.RWMutex
	skins   = map[SkinID]Skin{}
)

func init() {
	tokens.SetRadiusFunc(func(flat float32) float32 {
		skin, ok := lookupSkin(CurrentSkin())
		if !ok || skin.Radius == nil {
			return flat
		}
		return skin.Radius(flat)
	})
}

// RegisterSkin registers or replaces a custom Skin by its ID.
func RegisterSkin(skin Skin) {
	if skin.ID == SkinFlat {
		return
	}
	skinsMu.Lock()
	defer skinsMu.Unlock()
	skins[skin.ID] = skin
}

func lookupSkin(id SkinID) (Skin, bool) {
	if id == SkinFlat {
		return Skin{}, false
	}
	skinsMu.RLock()
	skin, ok := skins[id]
	skinsMu.RUnlock()
	return skin, ok
}

// CurrentSkin returns the SkinID of the currently applied theme.
func CurrentSkin() SkinID {
	application := fyne.CurrentApp()
	if application == nil {
		return SkinFlat
	}
	applied, ok := application.Settings().Theme().(Theme)
	if !ok {
		return SkinFlat
	}
	return skinFor(applied.Palette)
}

// NeedleColor returns the needle color from the active skin, or the
// standard foreground color for flat themes.
func NeedleColor() color.Color {
	if skin, ok := lookupSkin(CurrentSkin()); ok && skin.NeedleColor != nil {
		return skin.NeedleColor()
	}
	return ftheme.Color(ftheme.ColorNameForeground)
}
