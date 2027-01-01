// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package tile provides selectable option tiles (compact or with art) and choice cards.
package tile

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// FaceDecorator lets external skins add optional layers to Tile and ChoiceCard.
type FaceDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(pos fyne.Position, size fyne.Size)
	Apply(selected, hovered bool)
}

var (
	faceDecMu      sync.RWMutex
	faceDecorators = map[theme.SkinID]func() FaceDecorator{}
)

// RegisterFaceDecorator registers an optional FaceDecorator for skinID.
func RegisterFaceDecorator(skinID theme.SkinID, factory func() FaceDecorator) {
	faceDecMu.Lock()
	defer faceDecMu.Unlock()
	if factory == nil {
		delete(faceDecorators, skinID)
		return
	}
	faceDecorators[skinID] = factory
}

func currentFaceDecorator() FaceDecorator {
	faceDecMu.RLock()
	factory := faceDecorators[theme.CurrentSkin()]
	faceDecMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory()
}

const (
	tilePadding   float32 = 10
	tileIconSize  float32 = 16
	tileArtHeight float32 = 96
)

// Tile is one option in a grid of choices, focusable and selectable via click,
// Space, or Return. Passing nil art creates a compact centered tile.
type Tile struct {
	widget.BaseWidget
	icon             fyne.Resource
	tintIcon         bool
	title, caption   string
	art              fyne.CanvasObject
	selected         bool
	disabled         bool
	hovered, focused bool
	tapped           func()
}

// New creates a Tile.
func New(icon fyne.Resource, title, caption string, art fyne.CanvasObject, tapped func()) *Tile {
	t := &Tile{icon: icon, tintIcon: true, title: title, caption: caption, art: art, tapped: tapped}
	t.ExtendBaseWidget(t)
	return t
}

func (t *Tile) KeepIconColors()  { t.tintIcon = false }
func (t *Tile) Selected() bool   { return t.selected }
func (t *Tile) Title() string    { return t.title }
func (t *Tile) Disabled() bool   { return t.disabled }
func (t *Tile) SetSelected(v bool) {
	if t.selected != v {
		t.selected = v
		t.Refresh()
	}
}
func (t *Tile) SetEnabled(enabled bool) {
	if t.disabled != !enabled {
		t.disabled = !enabled
		t.Refresh()
	}
}
func (t *Tile) SetCaption(caption string) {
	if t.caption != caption {
		t.caption = caption
		t.Refresh()
	}
}

func (t *Tile) choose() {
	if !t.disabled && t.tapped != nil {
		t.tapped()
	}
}

func (t *Tile) Tapped(*fyne.PointEvent) {
	t.choose()
	if !t.disabled {
		if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
			c.Focus(t)
		}
	}
}

func (t *Tile) FocusGained()   { t.focused = true; t.Refresh() }
func (t *Tile) FocusLost()     { t.focused = false; t.Refresh() }
func (*Tile) TypedRune(rune)   {}
func (t *Tile) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		t.choose()
	}
}
func (t *Tile) Cursor() desktop.Cursor {
	if t.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}
func (t *Tile) MouseIn(*desktop.MouseEvent)    { t.hovered = true; t.Refresh() }
func (*Tile) MouseMoved(*desktop.MouseEvent)   {}
func (t *Tile) MouseOut()                      { t.hovered = false; t.Refresh() }

func (t *Tile) CreateRenderer() fyne.WidgetRenderer {
	r := &tileRenderer{
		tile:       t,
		background: canvas.NewRectangle(nil),
		focus:      canvas.NewRectangle(nil),
		icon:       canvas.NewImageFromResource(t.icon),
		check:      canvas.NewImageFromResource(ftheme.ConfirmIcon()),
		title:      canvas.NewText(t.title, nil),
		caption:    canvas.NewText(t.caption, nil),
		decorators: map[theme.SkinID]FaceDecorator{},
	}
	r.background.CornerRadius = tokens.RadiusCard()
	r.focus.CornerRadius = tokens.RadiusCard() + 2
	r.focus.StrokeWidth = tokens.StrokeEmphasis
	r.title.TextStyle.Bold = true
	r.caption.TextSize = tokens.TextSizeCaption
	r.icon.FillMode = canvas.ImageFillContain
	r.check.FillMode = canvas.ImageFillContain
	if t.art == nil {
		r.title.Alignment = fyne.TextAlignCenter
		r.caption.Alignment = fyne.TextAlignCenter
	}
	r.Refresh()
	return r
}

type tileRenderer struct {
	tile              *Tile
	background, focus *canvas.Rectangle
	icon, check       *canvas.Image
	title, caption    *canvas.Text
	decorators        map[theme.SkinID]FaceDecorator
}

func (r *tileRenderer) activeDecorator() FaceDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentFaceDecorator()
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *tileRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(fyne.Position{}, size)
	}
	r.focus.Move(fyne.NewPos(-2, -2))
	r.focus.Resize(size.AddWidthHeight(4, 4))
	tw := max(0, size.Width-2*tilePadding)
	r.title.Text = fitCardText(r.tile.title, tw, r.title)
	r.caption.Text = fitCardText(r.tile.caption, tw, r.caption)
	th := r.title.MinSize().Height
	ch := r.caption.MinSize().Height
	art := r.tile.art
	if art == nil {
		block := tileIconSize + 4 + th + ch
		top := (size.Height - block) / 2
		r.icon.Move(fyne.NewPos((size.Width-tileIconSize)/2, top))
		r.icon.Resize(fyne.NewSquareSize(tileIconSize))
		r.title.Move(fyne.NewPos(tilePadding, top+tileIconSize+4))
		r.title.Resize(fyne.NewSize(tw, th))
		r.caption.Move(fyne.NewPos(tilePadding, top+tileIconSize+4+th))
		r.caption.Resize(fyne.NewSize(tw, ch))
		return
	}
	r.icon.Move(fyne.NewPos(tilePadding, tilePadding))
	r.icon.Resize(fyne.NewSquareSize(tileIconSize))
	r.check.Move(fyne.NewPos(size.Width-tilePadding-tileIconSize, tilePadding))
	r.check.Resize(fyne.NewSquareSize(tileIconSize))
	artTop := tilePadding + tileIconSize
	artH := max(0, size.Height-artTop-th-ch-2*tilePadding)
	art.Move(fyne.NewPos(tilePadding, artTop))
	art.Resize(fyne.NewSize(tw, artH))
	textTop := size.Height - tilePadding - th - ch
	r.title.Move(fyne.NewPos(tilePadding, textTop))
	r.title.Resize(fyne.NewSize(tw, th))
	r.caption.Move(fyne.NewPos(tilePadding, textTop+th))
	r.caption.Resize(fyne.NewSize(tw, ch))
}

func (r *tileRenderer) MinSize() fyne.Size {
	text := r.title.MinSize().Height + r.caption.MinSize().Height
	if r.tile.art == nil {
		return fyne.NewSize(96, tileIconSize+4+text+2*tilePadding+8)
	}
	return fyne.NewSize(150, tilePadding+tileIconSize+tileArtHeight+text+2*tilePadding)
}

func (r *tileRenderer) Refresh() {
	t := r.tile
	r.background.CornerRadius, r.focus.CornerRadius = tokens.RadiusCard(), tokens.RadiusCard()+2
	primary := ftheme.Color(ftheme.ColorNamePrimary)
	r.background.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.background.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.background.StrokeWidth = tokens.StrokeHairline
	iconColor := ftheme.ColorNamePlaceHolder
	switch {
	case t.selected:
		r.background.FillColor = cardAlpha(primary, 0x22)
		r.background.StrokeColor = primary
		r.background.StrokeWidth = tokens.StrokeEmphasis
		iconColor = ftheme.ColorNamePrimary
	case t.hovered && !t.disabled:
		r.background.FillColor = ftheme.Color(ftheme.ColorNameHover)
	}
	fg := ftheme.Color(ftheme.ColorNameForeground)
	if t.disabled && !t.selected {
		fg = ftheme.Color(ftheme.ColorNameDisabled)
		iconColor = ftheme.ColorNameDisabled
	}
	r.focus.FillColor = nil
	r.focus.StrokeColor = nil
	if t.focused {
		r.focus.StrokeColor = ftheme.Color(ftheme.ColorNameFocus)
	}
	r.icon.Resource = t.icon
	if t.tintIcon || t.disabled {
		r.icon.Resource = ftheme.NewColoredResource(t.icon, iconColor)
	}
	r.icon.Hidden = t.icon == nil
	r.check.Resource = ftheme.NewColoredResource(ftheme.ConfirmIcon(), ftheme.ColorNamePrimary)
	r.check.Hidden = t.art == nil || !t.selected
	r.title.Color = fg
	r.caption.Text = t.caption
	r.caption.Color = ftheme.Color(ftheme.ColorNamePlaceHolder)
	if d := r.activeDecorator(); d != nil {
		d.Apply(t.selected, t.hovered && !t.disabled)
	}
	r.Layout(t.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}

func (r *tileRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.focus, r.background}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	objs = append(objs, r.icon, r.check, r.title, r.caption)
	if r.tile.art != nil {
		objs = append(objs, r.tile.art)
	}
	return objs
}

func (*tileRenderer) Destroy() {}

// ChoiceCard is one option of a card group: icon, bold title, and description.
type ChoiceCard struct {
	widget.BaseWidget
	icon        fyne.Resource
	title       string
	description string
	selected    bool
	disabled    bool
	hovered     bool
	tapped      func()
}

// NewChoiceCard creates a ChoiceCard.
func NewChoiceCard(icon fyne.Resource, title, description string, tapped func()) *ChoiceCard {
	c := &ChoiceCard{icon: icon, title: title, description: description, tapped: tapped}
	c.ExtendBaseWidget(c)
	return c
}

func (c *ChoiceCard) Selected() bool { return c.selected }
func (c *ChoiceCard) Title() string  { return c.title }
func (c *ChoiceCard) SetSelected(v bool) {
	if c.selected != v {
		c.selected = v
		c.Refresh()
	}
}
func (c *ChoiceCard) SetEnabled(enabled bool) {
	if c.disabled == !enabled {
		return
	}
	c.disabled = !enabled
	c.Refresh()
}
func (c *ChoiceCard) Tapped(*fyne.PointEvent) {
	if !c.disabled && c.tapped != nil {
		c.tapped()
	}
}
func (c *ChoiceCard) Cursor() desktop.Cursor {
	if c.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}
func (c *ChoiceCard) MouseIn(*desktop.MouseEvent)  { c.hovered = true; c.Refresh() }
func (*ChoiceCard) MouseMoved(*desktop.MouseEvent) {}
func (c *ChoiceCard) MouseOut()                    { c.hovered = false; c.Refresh() }

func (c *ChoiceCard) CreateRenderer() fyne.WidgetRenderer {
	r := &choiceCardRenderer{
		card:        c,
		background:  canvas.NewRectangle(nil),
		icon:        canvas.NewImageFromResource(c.icon),
		title:       canvas.NewText(c.title, nil),
		description: canvas.NewText(c.description, nil),
		decorators:  map[theme.SkinID]FaceDecorator{},
	}
	r.background.CornerRadius = tokens.RadiusCard()
	r.title.TextStyle.Bold = true
	r.description.TextSize = tokens.TextSizeCaption
	r.icon.FillMode = canvas.ImageFillContain
	r.Refresh()
	return r
}

type choiceCardRenderer struct {
	card               *ChoiceCard
	background         *canvas.Rectangle
	icon               *canvas.Image
	title, description *canvas.Text
	decorators         map[theme.SkinID]FaceDecorator
}

func (r *choiceCardRenderer) activeDecorator() FaceDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentFaceDecorator()
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *choiceCardRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(fyne.Position{}, size)
	}
	r.icon.Move(fyne.NewPos(16, (size.Height-24)/2))
	r.icon.Resize(fyne.NewSquareSize(24))
	tw := max(0, size.Width-72)
	r.title.Text = fitCardText(r.card.title, tw, r.title)
	r.description.Text = fitCardText(r.card.description, tw, r.description)
	th := r.title.MinSize().Height
	top := (size.Height - th - r.description.MinSize().Height) / 2
	r.title.Move(fyne.NewPos(58, top))
	r.description.Move(fyne.NewPos(58, top+th))
}

func (*choiceCardRenderer) MinSize() fyne.Size { return fyne.NewSize(240, 50) }

func (r *choiceCardRenderer) Refresh() {
	c := r.card
	r.background.CornerRadius = tokens.RadiusCard()
	primary := ftheme.Color(ftheme.ColorNamePrimary)
	r.background.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.background.StrokeColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.background.StrokeWidth = tokens.StrokeHairline
	iconColor := ftheme.ColorNameForeground
	switch {
	case c.selected:
		r.background.FillColor = cardAlpha(primary, 0x22)
		r.background.StrokeColor = primary
		r.background.StrokeWidth = tokens.StrokeEmphasis
		iconColor = ftheme.ColorNamePrimary
	case c.hovered && !c.disabled:
		r.background.FillColor = ftheme.Color(ftheme.ColorNameHover)
	}
	fg := ftheme.Color(ftheme.ColorNameForeground)
	if c.disabled && !c.selected {
		fg = ftheme.Color(ftheme.ColorNameDisabled)
		iconColor = ftheme.ColorNameDisabled
	}
	r.icon.Resource = ftheme.NewColoredResource(c.icon, iconColor)
	r.title.Color = fg
	r.description.Color = ftheme.Color(ftheme.ColorNamePlaceHolder)
	if d := r.activeDecorator(); d != nil {
		d.Apply(c.selected, c.hovered && !c.disabled)
	}
	r.Layout(c.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}

func (r *choiceCardRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.background}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	return append(objs, r.icon, r.title, r.description)
}

func (*choiceCardRenderer) Destroy() {}

func fitCardText(value string, width float32, text *canvas.Text) string {
	runes := []rune(value)
	result := value
	for len(runes) > 0 && fyne.MeasureText(result, text.TextSize, text.TextStyle).Width > width {
		runes = runes[:len(runes)-1]
		result = string(runes) + "…"
	}
	return result
}

func cardAlpha(value color.Color, alpha uint8) color.Color {
	c := color.NRGBAModel.Convert(value).(color.NRGBA)
	c.A = alpha
	return c
}
