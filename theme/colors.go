// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package theme provides toneui colors, typography, measurements, and
// extensible flat color themes for light, dark, and system appearance modes.
package theme

import "fyne.io/fyne/v2"

// Custom interface color tokens beyond Fyne's built-in names.
const (
	// Surfaces, from the window background up.
	PrimaryPanelColor     fyne.ThemeColorName = "toneFlowPrimaryPanel"
	TimelineHeaderSurface fyne.ThemeColorName = "toneFlowTimelineHeaderSurface"
	PanelColor            fyne.ThemeColorName = "examplesPanel"
	PanelBorderColor      fyne.ThemeColorName = "workspacePanelBorder"
	FloatingSurfaceColor  fyne.ThemeColorName = "toneFlowFloatingSurface"
	FolderIconColor       fyne.ThemeColorName = "toneFlowFolderIcon"

	// Elevated menus, confirmation modals, and their backdrops.
	MenuSurfaceColor    fyne.ThemeColorName = "toneFlowMenuSurface"
	MenuShadowColor     fyne.ThemeColorName = "toneFlowMenuShadow"
	ModalSurfaceColor   fyne.ThemeColorName = "toneFlowModalSurface"
	ModalBackdropColor  fyne.ThemeColorName = "toneFlowModalBackdrop"
	RowAlternateColor   fyne.ThemeColorName = "toneFlowRowAlternate"
	RowSelectionOutline fyne.ThemeColorName = "toneFlowRowSelectionOutline"

	// SelectionBorderColor outlines a selected list row.
	SelectionBorderColor fyne.ThemeColorName = "examplesSelectionBorder"
	// InputErrorColor outlines an entry whose text is not valid.
	InputErrorColor fyne.ThemeColorName = "toneFlowInputError"

	// TimelineCanvasColor fills the workspace canvas area inside its panel.
	TimelineCanvasColor fyne.ThemeColorName = "toneFlowTimelineCanvas"
	// TimelineGridColor draws dashed guide lines over the canvas.
	TimelineGridColor fyne.ThemeColorName = "toneFlowTimelineGrid"
	// CreatorAccentColor is the secondary header accent hue.
	CreatorAccentColor fyne.ThemeColorName = "toneFlowCreatorAccent"
	// SliderTrackColor colors the inactive segment of sliders.
	SliderTrackColor fyne.ThemeColorName = "toneFlowSliderTrack"
	// ControlBorderColor is a soft control outline derived from border and surface.
	ControlBorderColor fyne.ThemeColorName = "toneFlowControlBorder"

	// TabIconForeground is a sentinel resolved by tab buttons to their own
	// foreground so a selected tab's icon follows its text color.
	TabIconForeground fyne.ThemeColorName = "toneFlowTabIconForeground"
)

// BaseTokens returns the custom tokens every built-in palette defines.
func BaseTokens() []fyne.ThemeColorName {
	return []fyne.ThemeColorName{
		PrimaryPanelColor, TimelineHeaderSurface, PanelColor, PanelBorderColor,
		FloatingSurfaceColor, FolderIconColor, MenuSurfaceColor, MenuShadowColor,
		ModalSurfaceColor, ModalBackdropColor, RowAlternateColor, RowSelectionOutline,
		SelectionBorderColor, InputErrorColor, TimelineCanvasColor, TimelineGridColor,
		CreatorAccentColor, SliderTrackColor, ControlBorderColor,
	}
}
