// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package separator renders shared horizontal separators visible on themed surfaces.
package separator

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Separator uses a subtle border color that remains visible on popup surfaces.
type Separator struct {
	widget.BaseWidget
}

// New creates a compact horizontal separator.
func New() *Separator {
	s := &Separator{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *Separator) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{separator: s, line: canvas.NewRectangle(nil)}
	r.Refresh()
	return r
}

type renderer struct {
	separator *Separator
	line      *canvas.Rectangle
}

func (r *renderer) Layout(size fyne.Size) {
	r.line.Move(fyne.NewPos(0, (size.Height-1)/2))
	r.line.Resize(fyne.NewSize(size.Width, 1))
}

func (*renderer) MinSize() fyne.Size {
	return fyne.NewSize(1, 1)
}

func (r *renderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.line}
}

func (*renderer) Destroy() {}

func (r *renderer) Refresh() {
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	r.line.FillColor = r.separator.Theme().Color(theme.ColorNameInputBorder, variant)
	r.Layout(r.separator.Size())
	r.line.Refresh()
}
