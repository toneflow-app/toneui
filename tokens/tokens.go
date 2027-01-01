// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package tokens defines shared shape, stroke, and type measurements for
// toneui components.
package tokens

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Corner radius base scale shared by every component.
const (
	RadiusSmallBase    float32 = 6
	RadiusControlBase  float32 = 7
	RadiusCardBase     float32 = 8
	RadiusSurfaceBase  float32 = 12
	RadiusCheckboxBase float32 = 4
)

var (
	radiusMu sync.RWMutex
	radiusFn = func(flat float32) float32 { return flat }
)

// SetRadiusFunc overrides how base radii are resolved for the active theme
// or skin. Passing nil restores the default flat radius scale.
func SetRadiusFunc(fn func(flat float32) float32) {
	radiusMu.Lock()
	defer radiusMu.Unlock()
	if fn == nil {
		radiusFn = func(flat float32) float32 { return flat }
		return
	}
	radiusFn = fn
}

func resolveRadius(flat float32) float32 {
	radiusMu.RLock()
	fn := radiusFn
	radiusMu.RUnlock()
	return fn(flat)
}

// RadiusSmall rounds inner focus rings, chips, and compact markers.
func RadiusSmall() float32 { return resolveRadius(RadiusSmallBase) }

// RadiusControl rounds inputs, tabs, and toggle tiles.
func RadiusControl() float32 { return resolveRadius(RadiusControlBase) }

// RadiusCard rounds cards, list rows, menus, and embedded documents.
func RadiusCard() float32 { return resolveRadius(RadiusCardBase) }

// RadiusSurface rounds workspace panels, modals, and floating surfaces.
func RadiusSurface() float32 { return resolveRadius(RadiusSurfaceBase) }

// RadiusCheckbox rounds checkboxes and compact selection marks.
func RadiusCheckbox() float32 { return resolveRadius(RadiusCheckboxBase) }

// Stroke widths distinguish resting outlines from emphasized states.
const (
	// StrokeFine is a restrained outline for standard secondary buttons.
	StrokeFine     float32 = 0.5
	StrokeHairline float32 = 1
	StrokeEmphasis float32 = 2
)

// Text sizes complement the theme's standard text size.
const (
	TextSizeCaption float32 = 12
	TextSizeHeading float32 = 18
)

// TextSizeBody returns the theme's standard text size.
func TextSizeBody() float32 {
	return theme.Size(theme.SizeNameText)
}

// PillRadius fully rounds the shorter side of size.
func PillRadius(size fyne.Size) float32 {
	return min(size.Width, size.Height) / 2
}
