// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package colorutil provides small color math and theme-lookup helpers.
package colorutil

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Color returns the named color from the application theme.
func Color(name fyne.ThemeColorName) color.Color {
	return theme.Color(name)
}

// RGB converts a 0xRRGGBB integer to an opaque NRGBA color.
func RGB(value uint32) color.NRGBA {
	return color.NRGBA{
		R: uint8(value >> 16),
		G: uint8(value >> 8),
		B: uint8(value),
		A: 255,
	}
}

// Translucent converts a 0xRRGGBB integer to an NRGBA color with alpha.
func Translucent(value uint32, alpha uint8) color.NRGBA {
	result := RGB(value)
	result.A = alpha
	return result
}

// MixRGB blends two 0xRRGGBB colors using the given weights.
func MixRGB(base, overlay, baseWeight, overlayWeight uint32) uint32 {
	weight := baseWeight + overlayWeight
	if weight == 0 {
		return base
	}
	mix := func(shift uint) uint32 {
		first, second := (base>>shift)&0xff, (overlay>>shift)&0xff
		return (first*baseWeight + second*overlayWeight) / weight
	}
	return mix(16)<<16 | mix(8)<<8 | mix(0)
}

// SelectionTint mixes an accent color into a surface color for selected rows.
func SelectionTint(accent, surface uint32, amount float64) uint32 {
	mix := func(shift uint) uint32 {
		from, to := float64(surface>>shift&0xff), float64(accent>>shift&0xff)
		return uint32(from+(to-from)*amount+.5) << shift
	}
	return mix(16) | mix(8) | mix(0)
}
