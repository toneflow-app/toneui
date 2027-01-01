// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package segmented defines a segmented control: mutually exclusive options
// sharing one rounded track.
package segmented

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

// Decorator lets external skins draw optional overlays on a SegmentedControl.
type Decorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size)
	Refresh()
}

var (
	decMu      sync.RWMutex
	decorators = map[theme.SkinID]func(*Control) Decorator{}
)

// RegisterDecorator registers an optional Decorator for skinID.
func RegisterDecorator(skinID theme.SkinID, factory func(*Control) Decorator) {
	decMu.Lock()
	defer decMu.Unlock()
	if factory == nil {
		delete(decorators, skinID)
		return
	}
	decorators[skinID] = factory
}

func currentDecorator(c *Control) Decorator {
	decMu.RLock()
	factory := decorators[theme.CurrentSkin()]
	decMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory(c)
}

// Control selects one of a few options shown side by side.
type Control struct {
	widget.DisableableWidget
	Options   []string
	Selected  int
	OnChanged func(int)
	hovered   int
	focused   bool
}

// New creates a segmented Control with the first option selected.
func New(options []string, changed func(int)) *Control {
	c := &Control{Options: options, OnChanged: changed, hovered: -1}
	c.ExtendBaseWidget(c)
	return c
}

// SetSelected selects index and invokes OnChanged if it changed.
func (c *Control) SetSelected(index int) {
	if index < 0 || index >= len(c.Options) || index == c.Selected {
		return
	}
	c.Selected = index
	c.Refresh()
	if c.OnChanged != nil {
		c.OnChanged(index)
	}
}

func (c *Control) segmentAt(x float32) int {
	if len(c.Options) == 0 || c.Size().Width <= 0 {
		return -1
	}
	idx := int(x / (c.Size().Width / float32(len(c.Options))))
	return max(0, min(len(c.Options)-1, idx))
}

func (c *Control) Tapped(event *fyne.PointEvent) {
	if !c.Disabled() {
		c.SetSelected(c.segmentAt(event.Position.X))
	}
}

func (c *Control) Cursor() desktop.Cursor {
	if c.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (c *Control) MouseIn(event *desktop.MouseEvent) { c.MouseMoved(event) }

func (c *Control) MouseMoved(event *desktop.MouseEvent) {
	if h := c.segmentAt(event.Position.X); h != c.hovered {
		c.hovered = h
		c.Refresh()
	}
}

func (c *Control) MouseOut()    { c.hovered = -1; c.Refresh() }
func (c *Control) FocusGained() { c.focused = true; c.Refresh() }
func (c *Control) FocusLost()   { c.focused = false; c.Refresh() }
func (c *Control) TypedRune(rune) {
}

func (c *Control) TypedKey(event *fyne.KeyEvent) {
	if c.Disabled() {
		return
	}
	switch event.Name {
	case fyne.KeyLeft:
		c.SetSelected(c.Selected - 1)
	case fyne.KeyRight:
		c.SetSelected(c.Selected + 1)
	}
}

func (c *Control) CreateRenderer() fyne.WidgetRenderer {
	r := &segmentedRenderer{
		control:    c,
		track:      canvas.NewRectangle(nil),
		focus:      canvas.NewRectangle(nil),
		decorators: map[theme.SkinID]Decorator{},
	}
	r.track.CornerRadius = tokens.RadiusControl()
	r.track.StrokeWidth = tokens.StrokeHairline
	r.focus.CornerRadius = tokens.RadiusSmall()
	r.focus.StrokeWidth = tokens.StrokeHairline
	r.rebuild()
	return r
}

type segmentedRenderer struct {
	control    *Control
	track      *canvas.Rectangle
	focus      *canvas.Rectangle
	segments   []*canvas.Rectangle
	labels     []*canvas.Text
	decorators map[theme.SkinID]Decorator
}

func (r *segmentedRenderer) activeDecorator() Decorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentDecorator(r.control)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

const segmentedInset float32 = 3

func (r *segmentedRenderer) rebuild() {
	r.segments, r.labels = nil, nil
	for _, option := range r.control.Options {
		seg := canvas.NewRectangle(nil)
		seg.CornerRadius = tokens.RadiusSmall()
		lbl := canvas.NewText(option, nil)
		lbl.Alignment = fyne.TextAlignCenter
		lbl.TextSize = ftheme.TextSize()
		r.segments = append(r.segments, seg)
		r.labels = append(r.labels, lbl)
	}
	r.Refresh()
}

func (r *segmentedRenderer) Layout(size fyne.Size) {
	r.track.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(size)
	}
	count := len(r.segments)
	if count == 0 {
		return
	}
	w := (size.Width - 2*segmentedInset) / float32(count)
	h := size.Height - 2*segmentedInset
	for i, seg := range r.segments {
		pos := fyne.NewPos(segmentedInset+float32(i)*w, segmentedInset)
		seg.Move(pos)
		seg.Resize(fyne.NewSize(w, h))
		lbl := r.labels[i]
		lh := lbl.MinSize().Height
		lbl.Move(fyne.NewPos(pos.X, pos.Y+(h-lh)/2))
		lbl.Resize(fyne.NewSize(w, lh))
	}
	sel := r.control.Selected
	if sel >= 0 && sel < count {
		r.focus.Move(r.segments[sel].Position())
		r.focus.Resize(r.segments[sel].Size())
	}
}

func (r *segmentedRenderer) MinSize() fyne.Size {
	widest := float32(0)
	for _, lbl := range r.labels {
		widest = max(widest, lbl.MinSize().Width)
	}
	pad := ftheme.Padding()
	return fyne.NewSize(
		float32(len(r.labels))*(widest+4*pad)+2*segmentedInset,
		ftheme.TextSize()+4*pad+2*segmentedInset,
	)
}

func (r *segmentedRenderer) Refresh() {
	if len(r.segments) != len(r.control.Options) {
		r.rebuild()
		return
	}
	r.track.CornerRadius = tokens.RadiusControl()
	for _, seg := range r.segments {
		seg.CornerRadius = tokens.RadiusSmall()
	}
	c := r.control
	r.track.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.track.StrokeColor = ftheme.Color(theme.ControlBorderColor)
	for i, seg := range r.segments {
		lbl := r.labels[i]
		lbl.Text = c.Options[i]
		lbl.TextStyle.Bold = i == c.Selected
		switch {
		case i == c.Selected:
			seg.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
			lbl.Color = ftheme.Color(ftheme.ColorNameForegroundOnPrimary)
		case i == c.hovered && !c.Disabled():
			seg.FillColor = ftheme.Color(ftheme.ColorNameHover)
			lbl.Color = ftheme.Color(ftheme.ColorNameForeground)
		default:
			seg.FillColor = color.Transparent
			lbl.Color = ftheme.Color(ftheme.ColorNameForeground)
		}
		if c.Disabled() {
			lbl.Color = ftheme.Color(ftheme.ColorNameDisabled)
			if i == c.Selected {
				seg.FillColor = ftheme.Color(ftheme.ColorNameDisabledButton)
			}
		}
		seg.Refresh()
		lbl.Refresh()
	}
	r.focus.FillColor = color.Transparent
	r.focus.StrokeColor = ftheme.Color(ftheme.ColorNameForegroundOnPrimary)
	r.focus.Hidden = !c.focused
	r.Layout(c.Size())
	if d := r.activeDecorator(); d != nil {
		d.Refresh()
	}
	r.track.Refresh()
	r.focus.Refresh()
}

func (r *segmentedRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.track}
	for _, seg := range r.segments {
		objs = append(objs, seg)
	}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	for _, lbl := range r.labels {
		objs = append(objs, lbl)
	}
	return append(objs, r.focus)
}

func (*segmentedRenderer) Destroy() {}
