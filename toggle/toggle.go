// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package toggle provides rounded checkbox tiles and theme toggle switches.
package toggle

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// TileDecorator lets external skins draw optional overlays on a checkbox Tile.
type TileDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(tilePos fyne.Position, tileSize fyne.Size)
	Refresh()
}

var (
	tileDecMu      sync.RWMutex
	tileDecorators = map[theme.SkinID]func(*Tile) TileDecorator{}
)

// RegisterTileDecorator registers an optional TileDecorator for skinID.
func RegisterTileDecorator(skinID theme.SkinID, factory func(*Tile) TileDecorator) {
	tileDecMu.Lock()
	defer tileDecMu.Unlock()
	if factory == nil {
		delete(tileDecorators, skinID)
		return
	}
	tileDecorators[skinID] = factory
}

func currentTileDecorator(t *Tile) TileDecorator {
	tileDecMu.RLock()
	factory := tileDecorators[theme.CurrentSkin()]
	tileDecMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory(t)
}

// Tile is a rounded checkbox tile with optional icon and label.
type Tile struct {
	widget.Check
	focused          bool
	hovered          bool
	pressed          bool
	dimWhenUnchecked bool
	Icon             fyne.Resource
}

// NewTile creates a checkbox tile whose label/icon dim when unchecked.
func NewTile(text string, icon fyne.Resource) *Tile {
	return newTile(text, icon, true)
}

// NewCheck creates a checkbox tile whose label stays full contrast when unchecked.
func NewCheck(text string) *Tile {
	return newTile(text, nil, false)
}

// NewCheckOnly creates a checkbox tile without icon or label.
func NewCheckOnly() *Tile {
	return newTile("", nil, true)
}

func newTile(text string, icon fyne.Resource, dimWhenUnchecked bool) *Tile {
	c := &Tile{Icon: icon, dimWhenUnchecked: dimWhenUnchecked}
	c.ExtendBaseWidget(c)
	c.Text = text
	c.Refresh()
	return c
}

func (c *Tile) Cursor() desktop.Cursor {
	if c.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (c *Tile) Tapped(*fyne.PointEvent) {
	if c.Disabled() {
		return
	}
	if s := fyne.CurrentApp().Driver().CanvasForObject(c); s != nil {
		s.Focus(c)
	}
	c.SetChecked(!c.Checked)
}

func (c *Tile) FocusGained()               { c.focused = true; c.Check.FocusGained() }
func (c *Tile) FocusLost()                 { c.focused = false; c.Check.FocusLost() }
func (c *Tile) MouseIn(*desktop.MouseEvent) { c.hovered = true; c.Refresh() }
func (c *Tile) MouseMoved(*desktop.MouseEvent) {
}
func (c *Tile) MouseOut() { c.hovered = false; c.pressed = false; c.Refresh() }
func (c *Tile) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary && !c.Disabled() {
		c.pressed = true
		c.Refresh()
	}
}
func (c *Tile) MouseUp(*desktop.MouseEvent) { c.pressed = false; c.Refresh() }

func (c *Tile) CreateRenderer() fyne.WidgetRenderer {
	r := &tileRenderer{
		control:    c,
		tile:       canvas.NewRectangle(nil),
		box:        canvas.NewRectangle(nil),
		check:      widget.NewIcon(ftheme.ConfirmIcon()),
		decorators: map[theme.SkinID]TileDecorator{},
	}
	if c.Icon != nil {
		r.icon = widget.NewIcon(c.Icon)
	}
	if c.Text != "" {
		r.label = canvas.NewText(c.Text, nil)
	}
	r.tile.CornerRadius = tokens.RadiusControl()
	r.box.CornerRadius = tokens.RadiusCheckbox()
	r.Refresh()
	return r
}

type tileRenderer struct {
	control    *Tile
	tile       *canvas.Rectangle
	box        *canvas.Rectangle
	check      *widget.Icon
	icon       *widget.Icon
	label      *canvas.Text
	decorators map[theme.SkinID]TileDecorator
}

func (r *tileRenderer) activeDecorator() TileDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentTileDecorator(r.control)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *tileRenderer) MinSize() fyne.Size {
	if r.label == nil && r.icon == nil {
		return fyne.NewSize(36, 38)
	}
	lw := float32(0)
	if r.label != nil {
		lw = r.label.MinSize().Width
	}
	return fyne.NewSize(72+lw, 38)
}

func (r *tileRenderer) Layout(size fyne.Size) {
	r.tile.Move(fyne.NewPos(0, (size.Height-36)/2))
	r.tile.Resize(fyne.NewSize(36, 36))
	if d := r.activeDecorator(); d != nil {
		d.Layout(r.tile.Position(), r.tile.Size())
	}
	r.box.Move(fyne.NewPos(8, (size.Height-20)/2))
	r.box.Resize(fyne.NewSize(20, 20))
	r.check.Move(fyne.NewPos(10, (size.Height-16)/2))
	r.check.Resize(fyne.NewSize(16, 16))
	if r.icon != nil {
		r.icon.Move(fyne.NewPos(44, (size.Height-20)/2))
		r.icon.Resize(fyne.NewSize(20, 20))
	}
	if r.label != nil {
		r.label.Move(fyne.NewPos(70, (size.Height-r.label.MinSize().Height)/2))
		r.label.Resize(r.label.MinSize())
	}
}

func (r *tileRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.tile}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	objs = append(objs, r.box, r.check)
	if r.icon != nil {
		objs = append(objs, r.icon)
	}
	if r.label != nil {
		objs = append(objs, r.label)
	}
	return objs
}

func (*tileRenderer) Destroy() {}

func (r *tileRenderer) Refresh() {
	c := r.control
	r.tile.CornerRadius = tokens.RadiusControl()
	r.box.CornerRadius = tokens.RadiusCheckbox()
	r.tile.FillColor = ftheme.Color(ftheme.ColorNameButton)
	if d := r.activeDecorator(); d != nil {
		d.Refresh()
	}
	if c.hovered && !c.Disabled() {
		r.tile.FillColor = ftheme.Color(ftheme.ColorNameHover)
	}
	if c.pressed && !c.Disabled() {
		r.tile.FillColor = ftheme.Color(ftheme.ColorNamePressed)
	}
	r.tile.StrokeWidth = 0
	if c.focused && !c.Disabled() {
		r.tile.StrokeWidth = tokens.StrokeHairline
		r.tile.StrokeColor = ftheme.Color(ftheme.ColorNameFocus)
	}
	r.box.StrokeWidth = tokens.StrokeHairline
	r.box.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.box.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	if r.label != nil {
		r.label.Text = c.Text
		r.label.TextSize = ftheme.TextSize()
		r.label.Color = ftheme.Color(ftheme.ColorNameForeground)
	}
	iconColor := ftheme.ColorNamePlaceHolder
	if !c.Checked && c.dimWhenUnchecked {
		if r.label != nil {
			r.label.Color = ftheme.Color(ftheme.ColorNameDisabled)
		}
		iconColor = ftheme.ColorNameDisabled
	}
	if c.Checked {
		r.box.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
		r.box.StrokeWidth = 0
		r.check.Show()
	} else {
		r.check.Hide()
	}
	if c.Disabled() {
		r.tile.FillColor = ftheme.Color(ftheme.ColorNameDisabledButton)
		r.box.StrokeColor = ftheme.Color(ftheme.ColorNameDisabled)
		if r.label != nil {
			r.label.Color = ftheme.Color(ftheme.ColorNameDisabled)
		}
		iconColor = ftheme.ColorNameDisabled
		if c.Checked {
			r.box.FillColor = ftheme.Color(ftheme.ColorNameDisabled)
		}
	}
	r.check.SetResource(ftheme.NewColoredResource(ftheme.ConfirmIcon(), ftheme.ColorNameForegroundOnPrimary))
	if r.icon != nil {
		r.icon.SetResource(ftheme.NewColoredResource(c.Icon, iconColor))
	}
	r.Layout(c.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}

// ThemeSwitch is a pill toggle switch for switching between light and dark themes.
type ThemeSwitch struct {
	widget.Check
	focused bool
}

// NewThemeSwitch creates a ThemeSwitch with localized "Light theme" label.
func NewThemeSwitch(changed func(bool)) *ThemeSwitch {
	c := &ThemeSwitch{}
	c.Text = uistrings.L("Light theme")
	c.OnChanged = changed
	c.ExtendBaseWidget(c)
	return c
}

func (c *ThemeSwitch) FocusGained() { c.focused = true; c.Check.FocusGained() }
func (c *ThemeSwitch) FocusLost()   { c.focused = false; c.Check.FocusLost() }

func (c *ThemeSwitch) Tapped(*fyne.PointEvent) {
	if c.Disabled() {
		return
	}
	if s := fyne.CurrentApp().Driver().CanvasForObject(c); s != nil {
		s.Focus(c)
	}
	c.SetChecked(!c.Checked)
}

func (c *ThemeSwitch) Cursor() desktop.Cursor {
	if c.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (c *ThemeSwitch) CreateRenderer() fyne.WidgetRenderer {
	r := &switchRenderer{
		control: c,
		track:   canvas.NewRectangle(nil),
		thumb:   canvas.NewCircle(nil),
		label:   canvas.NewText(c.Text, nil),
	}
	r.track.CornerRadius = tokens.PillRadius(fyne.NewSize(38, 22))
	r.Refresh()
	return r
}

type switchRenderer struct {
	control *ThemeSwitch
	track   *canvas.Rectangle
	thumb   *canvas.Circle
	label   *canvas.Text
}

func (r *switchRenderer) Layout(size fyne.Size) {
	y := (size.Height - 22) / 2
	r.track.Move(fyne.NewPos(0, y))
	r.track.Resize(fyne.NewSize(38, 22))
	x := float32(3)
	if r.control.Checked {
		x = 19
	}
	r.thumb.Move(fyne.NewPos(x, y+3))
	r.thumb.Resize(fyne.NewSize(16, 16))
	r.label.Move(fyne.NewPos(48, (size.Height-r.label.MinSize().Height)/2))
	r.label.Resize(r.label.MinSize())
}

func (r *switchRenderer) MinSize() fyne.Size {
	return fyne.NewSize(48+r.label.MinSize().Width, 38)
}

func (r *switchRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.thumb, r.label}
}

func (*switchRenderer) Destroy() {}

func (r *switchRenderer) Refresh() {
	r.track.FillColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.thumb.FillColor = ftheme.Color(ftheme.ColorNameForeground)
	if r.control.Checked {
		r.track.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
		r.thumb.FillColor = ftheme.Color(ftheme.ColorNameForegroundOnPrimary)
	}
	r.track.StrokeWidth = 0
	if r.control.focused {
		r.track.StrokeWidth = tokens.StrokeEmphasis
		r.track.StrokeColor = ftheme.Color(ftheme.ColorNameFocus)
	}
	r.label.Color = ftheme.Color(ftheme.ColorNameForeground)
	r.label.TextSize = tokens.TextSizeCaption
	r.Layout(r.control.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}
