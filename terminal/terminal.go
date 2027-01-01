// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package terminal provides a padded card surface for monospace console output.
package terminal

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/tokens"
)

// Surface wraps terminal content inside a rounded input-surface frame.
type Surface struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

// New creates a terminal Surface around content.
func New(content fyne.CanvasObject) *Surface {
	t := &Surface{content: content}
	t.ExtendBaseWidget(t)
	return t
}

func (t *Surface) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameInputBackground))
	bg.CornerRadius = tokens.RadiusCard()
	bg.StrokeWidth = tokens.StrokeHairline
	bg.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	content := container.New(layout.NewCustomPaddedLayout(12, 12, 12, 12), t.content)
	return &surfaceRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(bg, content)),
		background:     bg,
	}
}

type surfaceRenderer struct {
	fyne.WidgetRenderer
	background *canvas.Rectangle
}

func (r *surfaceRenderer) Refresh() {
	r.background.CornerRadius = tokens.RadiusCard()
	r.background.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.background.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.WidgetRenderer.Refresh()
}
