// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package themecard displays a selectable color theme card with a split
// light/dark miniature preview.
package themecard

import (
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/colorutil"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

const (
	cardPadding   float32 = 12
	cardHeader    float32 = 26
	cardSwatch    float32 = 18
	cardBadge     float32 = 20
	previewHeight float32 = 110
)

var lockIcon = fyne.NewStaticResource("theme-lock.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#000" d="M17 8h-1V6a4 4 0 0 0-8 0v2H7a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-9a2 2 0 0 0-2-2zm-7-2a2 2 0 0 1 4 0v2h-4V6zm2 10a1.5 1.5 0 1 1 0-3 1.5 1.5 0 0 1 0 3z"/></svg>`))

// Card displays a ColorTheme option with swatch, name, and preview.
type Card struct {
	widget.BaseWidget
	Theme    theme.ColorTheme
	OnTapped func()
	selected bool
	locked   bool
	hovered  bool
	focused  bool
}

// New creates a theme Card.
func New(colorTheme theme.ColorTheme, tapped func()) *Card {
	c := &Card{Theme: colorTheme, OnTapped: tapped}
	c.ExtendBaseWidget(c)
	return c
}

func (c *Card) SetLocked(locked bool) {
	if c.locked != locked {
		c.locked = locked
		c.Refresh()
	}
}

func (c *Card) SetSelected(selected bool) {
	if c.selected != selected {
		c.selected = selected
		c.Refresh()
	}
}

func (c *Card) Selected() bool { return c.selected }

func (c *Card) Tapped(*fyne.PointEvent) {
	if c.OnTapped != nil {
		c.OnTapped()
	}
}

func (*Card) Cursor() desktop.Cursor             { return desktop.PointerCursor }
func (c *Card) MouseIn(*desktop.MouseEvent)      { c.hovered = true; c.Refresh() }
func (*Card) MouseMoved(*desktop.MouseEvent)     {}
func (c *Card) MouseOut()                        { c.hovered = false; c.Refresh() }
func (c *Card) FocusGained()                     { c.focused = true; c.Refresh() }
func (c *Card) FocusLost()                       { c.focused = false; c.Refresh() }
func (*Card) TypedRune(rune)                     {}
func (c *Card) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		c.Tapped(nil)
	}
}

func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	r := &cardRenderer{
		card:       c,
		background: canvas.NewRectangle(color.Transparent),
		swatch:     canvas.NewRectangle(theme.PaletteColor(c.Theme.ID, false, ftheme.ColorNamePrimary)),
		name:       canvas.NewText(cardName(c.Theme), nil),
		badge:      canvas.NewCircle(nil),
		check:      widget.NewIcon(ftheme.NewColoredResource(ftheme.ConfirmIcon(), ftheme.ColorNameForegroundOnPrimary)),
		preview:    canvas.NewRaster(themePreview(c.Theme.ID)),
	}
	r.background.CornerRadius = tokens.RadiusSurface()
	r.swatch.CornerRadius = tokens.RadiusSmall()
	r.name.TextStyle.Bold = true
	r.preview.ScaleMode = canvas.ImageScaleSmooth
	r.Refresh()
	return r
}

func cardName(ct theme.ColorTheme) string {
	if ct.ID == theme.DefaultColorTheme {
		return uistrings.L("Default")
	}
	return ct.Name
}

type cardRenderer struct {
	card       *Card
	background *canvas.Rectangle
	swatch     *canvas.Rectangle
	name       *canvas.Text
	badge      *canvas.Circle
	check      *widget.Icon
	preview    *canvas.Raster
}

func (r *cardRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	top := cardPadding + (cardHeader-cardSwatch)/2
	r.swatch.Move(fyne.NewPos(cardPadding, top))
	r.swatch.Resize(fyne.NewSquareSize(cardSwatch))
	ns := r.name.MinSize()
	r.name.Move(fyne.NewPos(cardPadding+cardSwatch+10, cardPadding+(cardHeader-ns.Height)/2))
	badge := fyne.NewPos(size.Width-cardPadding-cardBadge, cardPadding+(cardHeader-cardBadge)/2)
	r.badge.Move(badge)
	r.badge.Resize(fyne.NewSquareSize(cardBadge))
	r.check.Move(badge.AddXY(3, 3))
	r.check.Resize(fyne.NewSquareSize(cardBadge - 6))
	pTop := cardPadding + cardHeader + 10
	r.preview.Move(fyne.NewPos(cardPadding, pTop))
	r.preview.Resize(fyne.NewSize(max(0, size.Width-2*cardPadding), max(0, size.Height-pTop-cardPadding)))
}

func (*cardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, cardPadding*2+cardHeader+10+previewHeight)
}

func (r *cardRenderer) Refresh() {
	c, bg := r.card, r.background
	bg.CornerRadius, r.swatch.CornerRadius = tokens.RadiusSurface(), tokens.RadiusSmall()
	bg.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	bg.StrokeColor, bg.StrokeWidth = ftheme.Color(ftheme.ColorNameSeparator), tokens.StrokeHairline
	if c.hovered {
		bg.FillColor = ftheme.Color(ftheme.ColorNameHover)
	}
	if c.selected || c.focused {
		primary := color.NRGBAModel.Convert(ftheme.Color(ftheme.ColorNamePrimary)).(color.NRGBA)
		bg.StrokeColor, bg.StrokeWidth = primary, 2
		if c.selected {
			primary.A = 0x22
			bg.FillColor = primary
		}
	}
	r.name.Color = ftheme.Color(ftheme.ColorNameForeground)
	r.badge.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
	icon := ftheme.ConfirmIcon()
	if c.locked {
		icon = lockIcon
	}
	r.check.Resource = ftheme.NewColoredResource(icon, ftheme.ColorNameForegroundOnPrimary)
	r.badge.Hidden, r.check.Hidden = !c.selected && !c.locked, !c.selected && !c.locked
	r.check.Refresh()
	canvas.Refresh(c)
}

func (r *cardRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.swatch, r.name, r.badge, r.check, r.preview}
}

func (*cardRenderer) Destroy() {}

type previewBox struct {
	x, y, w, h float32
	color      fyne.ThemeColorName
	round      bool
}

var previewScene = []previewBox{
	{0, 0, 1, 1, theme.TimelineCanvasColor, false},
	{0, 0, 1, .13, ftheme.ColorNameBackground, false},
	{0, .13, .12, .87, theme.PanelColor, false},
	{.12, .13, .88, .15, theme.PrimaryPanelColor, false},
	{.16, .18, .02, .05, ftheme.ColorNamePlaceHolder, false},
	{.2, .19, .16, .03, ftheme.ColorNameForeground, false},
	{.04, .2, .04, .03, ftheme.ColorNamePlaceHolder, false},
	{.04, .38, .04, .05, ftheme.ColorNamePlaceHolder, false},
	{.04, .56, .04, .05, ftheme.ColorNamePlaceHolder, false},
	{.04, .74, .04, .05, ftheme.ColorNamePlaceHolder, false},
	{.2, .37, .05, .1, ftheme.ColorNameSuccess, true},
	{.2, .54, .05, .1, ftheme.ColorNamePrimary, true},
	{.2, .71, .05, .1, theme.CreatorAccentColor, true},
	{.34, .37, .2, .1, ftheme.ColorNameHyperlink, false},
	{.6, .37, .2, .1, ftheme.ColorNameSuccess, false},
	{.86, .37, .14, .1, ftheme.ColorNamePrimary, false},
	{.34, .54, .34, .1, ftheme.ColorNamePrimary, false},
	{.72, .54, .28, .1, theme.CreatorAccentColor, false},
	{.48, .71, .3, .1, ftheme.ColorNameWarning, false},
	{.12, .9, .88, .01, theme.TimelineGridColor, false},
}

func themePreview(id string) func(width, height int) image.Image {
	return func(width, height int) image.Image {
		img := image.NewNRGBA(image.Rect(0, 0, width, height))
		if width <= 0 || height <= 0 {
			return img
		}
		palettes := [2]map[fyne.ThemeColorName]color.Color{
			theme.PaletteFor(id, true),
			theme.PaletteFor(id, false),
		}
		dots := []uint32{0xff5f57, 0xfebc2e, 0x28c840}
		radius := float32(height) / 18
		for y := range height {
			fy := float32(y) / float32(height)
			split := int(float32(width) * (.44 + .14*(1-fy)))
			for x := range width {
				side := 0
				if x >= split {
					side = 1
				}
				fx := float32(x) / float32(width)
				var pixel color.Color
				for _, box := range previewScene {
					if fx >= box.x && fx < box.x+box.w && fy >= box.y && fy < box.y+box.h {
						if box.round && !insideEllipse(fx, fy, box) {
							continue
						}
						pixel = palettes[side][box.color]
					}
				}
				for i, dot := range dots {
					cx := float32(height)*.065 + float32(i)*float32(height)*.11
					cy := float32(height) * .065
					if dx, dy := float32(x)-cx, float32(y)-cy; dx*dx+dy*dy <= radius*radius {
						pixel = colorutil.RGB(dot)
					}
				}
				if x == 0 || y == 0 || x == width-1 || y == height-1 {
					pixel = palettes[side][theme.PanelBorderColor]
				}
				img.Set(x, y, pixel)
			}
		}
		return img
	}
}

func insideEllipse(fx, fy float32, box previewBox) bool {
	dx := (fx - box.x - box.w/2) / (box.w / 2)
	dy := (fy - box.y - box.h/2) / (box.h / 2)
	return dx*dx+dy*dy <= 1
}
