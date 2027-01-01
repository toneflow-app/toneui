// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	ftheme "fyne.io/fyne/v2/theme"
	"github.com/toneflow-app/toneui/colorutil"
)

// PaletteSeed holds the core colors a theme variant chooses, as 0xRRGGBB.
type PaletteSeed struct {
	Dark bool
	// Surfaces, from the window background up to controls.
	Background, TimelineCanvas, TimelineGrid, PrimaryPanel, Panel, Control uint32
	Border, Separator                                                      uint32
	// Text.
	Foreground, Secondary, Disabled, DisabledButton uint32
	// Accent and selection; OnAccent is text and icons drawn on the accent.
	Accent, AccentPressed, Hyperlink, OnAccent, Selection, CreatorAccent uint32
	// Status and file colors.
	FolderIcon, Success, Warning, Error, InputError uint32
	// SkipLightSurfaceBlend preserves exact Control/PrimaryPanel colors in light mode.
	SkipLightSurfaceBlend bool
	// Customize allows external themes to override tokens or add extra skin tokens.
	Customize func(seed PaletteSeed, header uint32, colors map[fyne.ThemeColorName]color.Color)
}

// Colors derives every color token for the variant.
func (seed PaletteSeed) Colors() map[fyne.ThemeColorName]color.Color {
	if !seed.Dark && !seed.SkipLightSurfaceBlend {
		// Carry each palette's panel tint into its brightest surfaces.
		seed.Control = colorutil.MixRGB(seed.Control, seed.Panel, 1, 1)
		seed.PrimaryPanel = colorutil.MixRGB(seed.PrimaryPanel, seed.Panel, 2, 1)
	}

	// Dark variants float menus on the side-panel surface and cast black
	// shadows; light variants use lighter controls and foreground-tinted shadows.
	menu, modal, shade := seed.Control, seed.PrimaryPanel, seed.Foreground
	menuShadow, backdrop, shadow := uint8(64), uint8(140), uint8(16)
	focus, hover, pressed := uint8(64), uint8(20), uint8(48)
	if seed.Dark {
		menu, modal, shade = seed.Panel, seed.Panel, 0x000000
		menuShadow, backdrop, shadow = 100, 150, 24
		focus, hover, pressed = 100, 28, 90
	}
	sliderTrack := seed.Control
	if !seed.Dark {
		sliderTrack = seed.Secondary
	}
	controlBorder := seed.Border
	if !seed.Dark {
		controlBorder = colorutil.MixRGB(seed.Border, seed.Control, 6, 1)
	}
	header := seed.PrimaryPanel
	if !seed.Dark {
		header = colorutil.MixRGB(seed.TimelineCanvas, seed.Control, 1, 1)
	}

	colors := map[fyne.ThemeColorName]color.Color{
		TimelineHeaderSurface: colorutil.RGB(header),
		PanelColor:            colorutil.RGB(seed.Panel),
		PrimaryPanelColor:     colorutil.RGB(seed.PrimaryPanel),
		TimelineCanvasColor:   colorutil.RGB(seed.TimelineCanvas),
		TimelineGridColor:     colorutil.RGB(seed.TimelineGrid),
		PanelBorderColor:      colorutil.RGB(seed.Border),
		FloatingSurfaceColor:  colorutil.RGB(seed.Panel),
		FolderIconColor:       colorutil.RGB(seed.FolderIcon),
		MenuSurfaceColor:      colorutil.RGB(menu),
		MenuShadowColor:       colorutil.Translucent(shade, menuShadow),
		ModalSurfaceColor:     colorutil.RGB(modal),
		ModalBackdropColor:    colorutil.Translucent(shade, backdrop),
		RowAlternateColor:     colorutil.Translucent(seed.Foreground, 6),
		RowSelectionOutline:   colorutil.Translucent(seed.Accent, 110),
		SelectionBorderColor:  colorutil.RGB(seed.Accent),
		InputErrorColor:       colorutil.RGB(seed.InputError),
		CreatorAccentColor:    colorutil.RGB(seed.CreatorAccent),
		SliderTrackColor:      colorutil.RGB(sliderTrack),
		ControlBorderColor:    colorutil.RGB(controlBorder),

		ftheme.ColorNameOverlayBackground: colorutil.RGB(modal),
		ftheme.ColorNameMenuBackground:    colorutil.RGB(menu),
		ftheme.ColorNameBackground:        colorutil.RGB(seed.Background),
		ftheme.ColorNameForeground:        colorutil.RGB(seed.Foreground),
		ftheme.ColorNameInputBackground:   colorutil.RGB(seed.Control),
		ftheme.ColorNameButton:            colorutil.RGB(seed.Control),
		ftheme.ColorNameInputBorder:       colorutil.RGB(controlBorder),
		ftheme.ColorNameSeparator:         colorutil.RGB(seed.Separator),
		ftheme.ColorNameShadow:            colorutil.Translucent(shade, shadow),

		ftheme.ColorNamePrimary:             colorutil.RGB(seed.Accent),
		ftheme.ColorNameHyperlink:           colorutil.RGB(seed.Hyperlink),
		ftheme.ColorNameForegroundOnPrimary: colorutil.RGB(seed.OnAccent),
		ftheme.ColorNameSelection:           colorutil.RGB(seed.Selection),
		ftheme.ColorNameFocus:               colorutil.Translucent(seed.Accent, focus),
		ftheme.ColorNameHover:               colorutil.Translucent(seed.Accent, hover),
		ftheme.ColorNamePressed:             colorutil.Translucent(seed.AccentPressed, pressed),

		ftheme.ColorNamePlaceHolder:    colorutil.RGB(seed.Secondary),
		ftheme.ColorNameDisabled:       colorutil.RGB(seed.Disabled),
		ftheme.ColorNameDisabledButton: colorutil.RGB(seed.DisabledButton),
		ftheme.ColorNameSuccess:        colorutil.RGB(seed.Success),
		ftheme.ColorNameWarning:        colorutil.RGB(seed.Warning),
		ftheme.ColorNameError:          colorutil.RGB(seed.Error),
	}

	if seed.Customize != nil {
		seed.Customize(seed, header, colors)
	}
	return colors
}
