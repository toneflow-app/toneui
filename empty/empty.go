// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package empty provides centered empty-state views with an optional icon,
// title, message, and action button.
package empty

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/tokens"
)

// State displays a centered icon, heading, wrapping description, and optional
// primary/secondary action button.
type State struct {
	widget.BaseWidget
	icon    fyne.Resource
	title   *widget.Label
	message *widget.Label
	action  *button.Button
}

// New creates an empty State view. icon, title, and action are optional.
func New(icon fyne.Resource, title, message string, action *button.Button) *State {
	s := &State{
		icon:    icon,
		title:   widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		message: widget.NewLabel(message),
		action:  action,
	}
	s.message.Alignment = fyne.TextAlignCenter
	s.message.Wrapping = fyne.TextWrapWord
	s.message.Importance = widget.LowImportance
	s.ExtendBaseWidget(s)
	return s
}

// SetMessage updates the empty state description.
func (s *State) SetMessage(message string) {
	s.message.SetText(message)
}

func (s *State) CreateRenderer() fyne.WidgetRenderer {
	box := container.NewVBox()
	if s.icon != nil {
		tile := newIconTile(s.icon)
		box.Add(container.NewCenter(tile))
	}
	if s.title.Text != "" {
		box.Add(s.title)
	}
	if s.message.Text != "" {
		box.Add(s.message)
	}
	if s.action != nil {
		box.Add(container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), container.NewCenter(s.action)))
	}
	padded := container.New(layout.NewCustomPaddedLayout(20, 20, 24, 24), box)
	return widget.NewSimpleRenderer(container.NewBorder(nil, nil, nil, nil, container.NewVBox(layout.NewSpacer(), padded, layout.NewSpacer())))
}

type iconTile struct {
	widget.BaseWidget
	res fyne.Resource
}

func newIconTile(res fyne.Resource) *iconTile {
	t := &iconTile{res: res}
	t.ExtendBaseWidget(t)
	return t
}

func (t *iconTile) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	bg.StrokeWidth = tokens.StrokeHairline
	icon := widget.NewIcon(ftheme.NewColoredResource(t.res, ftheme.ColorNamePlaceHolder))
	r := &iconTileRenderer{tile: t, bg: bg, icon: icon}
	r.Refresh()
	return r
}

type iconTileRenderer struct {
	tile *iconTile
	bg   *canvas.Rectangle
	icon *widget.Icon
}

func (*iconTileRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(48) }

func (r *iconTileRenderer) Layout(size fyne.Size) {
	r.bg.Resize(size)
	r.icon.Move(fyne.NewPos((size.Width-24)/2, (size.Height-24)/2))
	r.icon.Resize(fyne.NewSquareSize(24))
}

func (r *iconTileRenderer) Refresh() {
	r.bg.CornerRadius = tokens.RadiusCard()
	r.bg.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.bg.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.icon.SetResource(ftheme.NewColoredResource(r.tile.res, ftheme.ColorNamePlaceHolder))
	r.bg.Refresh()
	r.Layout(r.tile.Size())
}

func (r *iconTileRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.bg, r.icon}
}

func (*iconTileRenderer) Destroy() {}
