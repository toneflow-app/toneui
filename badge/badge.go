// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package badge provides compact themed pill badges and counters.
package badge

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/tokens"
)

// Variant selects the semantic color treatment of a Badge.
type Variant int

const (
	Neutral Variant = iota
	Primary
	Success
	Warning
	Error
)

// Badge renders a compact pill label using semantic theme colors.
type Badge struct {
	widget.BaseWidget
	Text    string
	Variant Variant
}

// New creates a Badge with the given label and variant.
func New(text string, variant Variant) *Badge {
	b := &Badge{Text: text, Variant: variant}
	b.ExtendBaseWidget(b)
	return b
}

// NewCount creates a compact Primary counter badge.
func NewCount(count int) *Badge {
	return New(strconv.Itoa(count), Primary)
}

// SetText updates the badge text.
func (b *Badge) SetText(text string) {
	b.Text = text
	b.Refresh()
}

// SetVariant updates the badge variant.
func (b *Badge) SetVariant(v Variant) {
	b.Variant = v
	b.Refresh()
}

func (b *Badge) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Transparent)
	label := canvas.NewText(b.Text, ftheme.Color(ftheme.ColorNameForeground))
	label.TextSize = tokens.TextSizeCaption - 1
	label.TextStyle.Bold = true
	label.Alignment = fyne.TextAlignCenter
	r := &badgeRenderer{badge: b, background: bg, label: label}
	r.Refresh()
	return r
}

const (
	badgePadX float32 = 8
	badgePadY float32 = 2
)

type badgeRenderer struct {
	badge      *Badge
	background *canvas.Rectangle
	label      *canvas.Text
}

func (r *badgeRenderer) MinSize() fyne.Size {
	ts := r.label.MinSize()
	h := max(20, ts.Height+2*badgePadY)
	return fyne.NewSize(max(h, ts.Width+2*badgePadX), h)
}

func (r *badgeRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	r.background.CornerRadius = tokens.PillRadius(size)
	ts := r.label.MinSize()
	r.label.Move(fyne.NewPos(0, (size.Height-ts.Height)/2))
	r.label.Resize(fyne.NewSize(size.Width, ts.Height))
}

func (r *badgeRenderer) Refresh() {
	r.label.Text = r.badge.Text
	fg := ftheme.Color(ftheme.ColorNameForeground)
	bg := ftheme.Color(ftheme.ColorNameInputBackground)
	stroke := ftheme.Color(ftheme.ColorNameInputBorder)
	switch r.badge.Variant {
	case Primary:
		fg = ftheme.Color(ftheme.ColorNameForegroundOnPrimary)
		bg = ftheme.Color(ftheme.ColorNamePrimary)
		stroke = color.Transparent
	case Success:
		fg = ftheme.Color(ftheme.ColorNameSuccess)
		bg = withAlpha(fg, 0x28)
		stroke = withAlpha(fg, 0x70)
	case Warning:
		fg = ftheme.Color(ftheme.ColorNameWarning)
		bg = withAlpha(fg, 0x28)
		stroke = withAlpha(fg, 0x70)
	case Error:
		fg = ftheme.Color(ftheme.ColorNameError)
		bg = withAlpha(fg, 0x28)
		stroke = withAlpha(fg, 0x70)
	}
	r.label.Color = fg
	r.background.FillColor = bg
	r.background.StrokeColor = stroke
	r.background.StrokeWidth = tokens.StrokeHairline
	r.Layout(r.badge.Size())
	r.background.Refresh()
	r.label.Refresh()
}

func (r *badgeRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.label}
}

func (*badgeRenderer) Destroy() {}

func withAlpha(c color.Color, alpha uint8) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = alpha
	return n
}
