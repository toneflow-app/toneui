// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package header provides responsive action headers and theme-aware vertical separators.
package header

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const actionHeaderGap float32 = 12

type verticalSeparator struct{ widget.BaseWidget }

func (s *verticalSeparator) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(nil)
	line.SetMinSize(fyne.NewSize(1, 28))
	return &verticalSeparatorRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(line),
		line:           line,
	}
}

type verticalSeparatorRenderer struct {
	fyne.WidgetRenderer
	line *canvas.Rectangle
}

func (r *verticalSeparatorRenderer) Refresh() {
	r.line.FillColor = theme.Color(theme.ColorNameInputBorder)
	r.WidgetRenderer.Refresh()
}

// VerticalSeparator divides adjacent groups of compact controls.
func VerticalSeparator() fyne.CanvasObject {
	s := &verticalSeparator{}
	s.ExtendBaseWidget(s)
	return s
}

// ActionHeader keeps a panel title separate from atomic action groups. Narrow
// widths put actions below the title and wrap groups without replacing controls.
type ActionHeader struct {
	widget.BaseWidget
	heading    fyne.CanvasObject
	actions    []fyne.CanvasObject
	separators []fyne.CanvasObject
}

// NewActionHeader creates a responsive ActionHeader with optional action groups.
func NewActionHeader(heading fyne.CanvasObject, actions ...fyne.CanvasObject) *ActionHeader {
	h := &ActionHeader{
		heading: heading,
		actions: append([]fyne.CanvasObject(nil), actions...),
	}
	for range max(0, len(actions)-1) {
		h.separators = append(h.separators, VerticalSeparator())
	}
	h.ExtendBaseWidget(h)
	return h
}

func (h *ActionHeader) heightForWidth(width float32) float32 {
	return h.arrange(width, false)
}

func (h *ActionHeader) arrange(width float32, place bool) float32 {
	title := h.heading.MinSize()
	var total float32
	for i, action := range h.actions {
		total += action.MinSize().Width
		if i > 0 {
			total += actionHeaderGap*2 + 1
		}
	}
	if width <= 0 {
		width = title.Width + 16 + total
	}
	if place {
		for _, sep := range h.separators {
			sep.Hide()
		}
	}
	if title.Width+16+total <= width {
		height := title.Height
		for _, action := range h.actions {
			height = max(height, action.MinSize().Height)
		}
		if place {
			h.heading.Move(fyne.NewPos(0, (height-title.Height)/2))
			h.heading.Resize(title)
			h.placeRow(0, len(h.actions), width-total, 0, height)
		}
		return height
	}
	if place {
		h.heading.Move(fyne.NewPos(0, 0))
		h.heading.Resize(title)
	}
	y := title.Height + 8
	for start := 0; start < len(h.actions); {
		end := start
		rowWidth, rowHeight := float32(0), float32(0)
		for end < len(h.actions) {
			size := h.actions[end].MinSize()
			gap := float32(0)
			if end > start {
				gap = actionHeaderGap*2 + 1
			}
			if end > start && rowWidth+gap+size.Width > width {
				break
			}
			rowWidth += gap + size.Width
			rowHeight = max(rowHeight, size.Height)
			end++
		}
		if place {
			h.placeRow(start, end, max(0, width-rowWidth), y, rowHeight)
		}
		y += rowHeight
		if end < len(h.actions) {
			y += 8
		}
		start = end
	}
	return y
}

func (h *ActionHeader) placeRow(start, end int, x, y, height float32) {
	for i := start; i < end; i++ {
		if i > start {
			sep := h.separators[i-1]
			sep.Move(fyne.NewPos(x+actionHeaderGap, y+(height-24)/2))
			sep.Resize(fyne.NewSize(1, 24))
			sep.Show()
			x += actionHeaderGap*2 + 1
		}
		action := h.actions[i]
		size := action.MinSize()
		action.Move(fyne.NewPos(x, y+(height-size.Height)/2))
		action.Resize(size)
		x += size.Width
	}
}

func (h *ActionHeader) CreateRenderer() fyne.WidgetRenderer {
	return &actionHeaderRenderer{header: h}
}

type actionHeaderRenderer struct{ header *ActionHeader }

func (r *actionHeaderRenderer) Layout(size fyne.Size) {
	r.header.arrange(size.Width, true)
}

func (r *actionHeaderRenderer) MinSize() fyne.Size {
	width := r.header.heading.MinSize().Width
	for _, action := range r.header.actions {
		width = max(width, action.MinSize().Width)
	}
	return fyne.NewSize(width, r.header.heightForWidth(r.header.Size().Width))
}

func (r *actionHeaderRenderer) Objects() []fyne.CanvasObject {
	objects := []fyne.CanvasObject{r.header.heading}
	objects = append(objects, r.header.actions...)
	return append(objects, r.header.separators...)
}

func (*actionHeaderRenderer) Destroy() {}

func (r *actionHeaderRenderer) Refresh() {
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
	r.Layout(r.header.Size())
	canvas.Refresh(r.header)
}

// NewActionPanel pairs an ActionHeader with body content, measuring the header
// at the new width before allocating body height to avoid one-resize lag.
func NewActionPanel(h *ActionHeader, body fyne.CanvasObject) fyne.CanvasObject {
	return container.New(&actionPanelLayout{header: h}, h, body)
}

type actionPanelLayout struct{ header *ActionHeader }

func (l actionPanelLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	height := l.header.heightForWidth(size.Width)
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(size.Width, height))
	top := height + theme.Padding()
	objects[1].Move(fyne.NewPos(0, top))
	objects[1].Resize(fyne.NewSize(size.Width, max(0, size.Height-top)))
}

func (l actionPanelLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(
		max(objects[0].MinSize().Width, objects[1].MinSize().Width),
		objects[0].MinSize().Height+theme.Padding()+objects[1].MinSize().Height,
	)
}
