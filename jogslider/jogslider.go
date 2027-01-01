// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package jogslider provides a self-centering jog slider for values without a maximum.
package jogslider

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	jogHeight      float32 = 28
	jogEndWidth    float32 = 22
	jogThumbWidth  float32 = 24
	jogThumbHeight float32 = 16
	jogTickSpacing float32 = 8
	jogSettle              = 150 * time.Millisecond
	jogTrackHeight float32 = 14
	jogTickHeight  float32 = 6
	jogIconSize    float32 = 14
)

// JogSlider edits a value without a maximum. Its pill thumb rests in the
// middle of a ticked track; dragging reports an Offset from -1 to 1 and
// releasing eases it back to the middle.
type JogSlider struct {
	widget.DisableableWidget
	Offset                   float64
	OnChanged, OnChangeEnded func(offset float64)
	OnNudge                  func(direction int)

	shown     float64
	dragging  bool
	dragStart float32
	dragFrom  float64
	travel    float32
	focused   bool
	hovering  bool
	hoverX    float32
	settle    *fyne.Animation
}

// New creates a JogSlider at rest.
func New() *JogSlider {
	s := &JogSlider{}
	s.ExtendBaseWidget(s)
	return s
}

func (s *JogSlider) trackHalf() float32 {
	return max(1, s.Size().Width/2-jogEndWidth-jogThumbWidth/2)
}

func (s *JogSlider) Dragged(event *fyne.DragEvent) {
	if s.Disabled() {
		return
	}
	if !s.dragging {
		s.stopSettle()
		s.dragging = true
		s.dragStart = event.Position.X - event.Dragged.DX
		s.dragFrom = s.Offset
	}
	s.travel += event.Dragged.DX
	offset := s.dragFrom + float64((event.Position.X-s.dragStart)/s.trackHalf())
	s.Offset = max(-1, min(1, offset))
	s.shown = s.Offset
	s.Refresh()
	if s.OnChanged != nil {
		s.OnChanged(s.Offset)
	}
}

func (s *JogSlider) DragEnd() {
	if !s.dragging {
		return
	}
	s.dragging = false
	ended := s.Offset
	s.Offset = 0
	if s.OnChangeEnded != nil {
		s.OnChangeEnded(ended)
	}
	from := s.shown
	s.settle = fyne.NewAnimation(jogSettle, func(progress float32) {
		s.shown = from * float64(1-progress)
		s.Refresh()
	})
	s.settle.Curve = fyne.AnimationEaseOut
	s.settle.Start()
}

func (s *JogSlider) stopSettle() {
	if s.settle != nil {
		s.settle.Stop()
		s.settle = nil
	}
}

func (s *JogSlider) Tapped(event *fyne.PointEvent) {
	if s.Disabled() {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(s); c != nil {
		c.Focus(s)
	}
	if dir := s.endAt(event.Position.X); dir != 0 {
		s.nudge(dir)
	}
}

func (s *JogSlider) endAt(x float32) int {
	switch {
	case x < jogEndWidth:
		return -1
	case x > s.Size().Width-jogEndWidth:
		return 1
	}
	return 0
}

func (s *JogSlider) nudge(dir int) {
	if s.OnNudge != nil {
		s.OnNudge(dir)
	}
}

func (s *JogSlider) TypedKey(event *fyne.KeyEvent) {
	if s.Disabled() {
		return
	}
	switch event.Name {
	case fyne.KeyLeft, fyne.KeyDown:
		s.nudge(-1)
	case fyne.KeyRight, fyne.KeyUp:
		s.nudge(1)
	}
}

func (s *JogSlider) TypedRune(rune) {}
func (s *JogSlider) FocusGained()   { s.focused = true; s.Refresh() }
func (s *JogSlider) FocusLost()     { s.focused = false; s.Refresh() }

func (s *JogSlider) Cursor() desktop.Cursor {
	if s.Disabled() {
		return desktop.DefaultCursor
	}
	if s.hovering && s.endAt(s.hoverX) != 0 {
		return desktop.PointerCursor
	}
	return desktop.HResizeCursor
}

func (s *JogSlider) MouseIn(event *desktop.MouseEvent) { s.MouseMoved(event) }
func (s *JogSlider) MouseMoved(event *desktop.MouseEvent) {
	s.hovering, s.hoverX = true, event.Position.X
	s.Refresh()
}
func (s *JogSlider) MouseOut() { s.hovering = false; s.Refresh() }

func (s *JogSlider) MinSize() fyne.Size {
	s.ExtendBaseWidget(s)
	return fyne.NewSize(2*jogEndWidth+jogThumbWidth+4*jogTickSpacing, jogHeight)
}

func (s *JogSlider) CreateRenderer() fyne.WidgetRenderer {
	s.ExtendBaseWidget(s)
	r := &renderer{
		slider: s,
		track:  canvas.NewRectangle(nil),
		fill:   canvas.NewRectangle(nil),
		center: canvas.NewLine(nil),
		less:   canvas.NewImageFromResource(ftheme.NavigateBackIcon()),
		more:   canvas.NewImageFromResource(ftheme.NavigateNextIcon()),
		thumb:  canvas.NewRectangle(nil),
	}
	r.track.CornerRadius = jogTrackHeight / 2
	r.fill.CornerRadius = jogTrackHeight / 2
	r.thumb.CornerRadius = jogThumbHeight / 2
	r.center.StrokeWidth = 2
	for i := range r.grips {
		r.grips[i] = canvas.NewLine(nil)
		r.grips[i].StrokeWidth = 1
	}
	r.Refresh()
	return r
}

var (
	_ desktop.Cursorable = (*JogSlider)(nil)
	_ fyne.Focusable     = (*JogSlider)(nil)
	_ fyne.Draggable     = (*JogSlider)(nil)
)

type renderer struct {
	slider      *JogSlider
	track, fill *canvas.Rectangle
	center      *canvas.Line
	ticks       []*canvas.Line
	less, more  *canvas.Image
	thumb       *canvas.Rectangle
	grips       [3]*canvas.Line
	objects     []fyne.CanvasObject
	tickColor   color.Color
}

func (r *renderer) Layout(size fyne.Size) {
	s := r.slider
	midY := size.Height / 2
	trackTop := midY - jogTrackHeight/2
	r.track.Move(fyne.NewPos(0, trackTop))
	r.track.Resize(fyne.NewSize(size.Width, jogTrackHeight))
	iconTop := midY - jogIconSize/2
	r.less.Move(fyne.NewPos((jogEndWidth-jogIconSize)/2+2, iconTop))
	r.more.Move(fyne.NewPos(size.Width-jogEndWidth+(jogEndWidth-jogIconSize)/2-2, iconTop))
	r.less.Resize(fyne.NewSquareSize(jogIconSize))
	r.more.Resize(fyne.NewSquareSize(jogIconSize))

	midX := size.Width / 2
	thumbX := midX + float32(s.shown)*s.trackHalf()
	r.layoutTicks(size, midY)
	r.center.Position1 = fyne.NewPos(midX, midY-jogTrackHeight/2+2)
	r.center.Position2 = fyne.NewPos(midX, midY+jogTrackHeight/2-2)

	left, right := min(midX, thumbX), max(midX, thumbX)
	r.fill.Hidden = right-left < 1
	r.fill.Move(fyne.NewPos(left, trackTop))
	r.fill.Resize(fyne.NewSize(right-left, jogTrackHeight))

	r.thumb.Move(fyne.NewPos(thumbX-jogThumbWidth/2, midY-jogThumbHeight/2))
	r.thumb.Resize(fyne.NewSize(jogThumbWidth, jogThumbHeight))
	for i, grip := range r.grips {
		x := thumbX + float32(i-1)*4
		grip.Position1 = fyne.NewPos(x, midY-3)
		grip.Position2 = fyne.NewPos(x, midY+3)
	}
}

func (r *renderer) layoutTicks(size fyne.Size, midY float32) {
	left, right := jogEndWidth, size.Width-jogEndWidth
	phase := float32(math.Mod(float64(r.slider.travel), float64(jogTickSpacing)))
	if phase < 0 {
		phase += jogTickSpacing
	}
	count := 0
	for x := left + phase; x < right; x += jogTickSpacing {
		if count == len(r.ticks) {
			tick := canvas.NewLine(r.tickColor)
			tick.StrokeWidth = 1
			r.ticks = append(r.ticks, tick)
			r.objects = nil
		}
		tick := r.ticks[count]
		tick.Hidden = false
		tick.Position1 = fyne.NewPos(x, midY-jogTickHeight/2)
		tick.Position2 = fyne.NewPos(x, midY+jogTickHeight/2)
		count++
	}
	for _, tick := range r.ticks[count:] {
		tick.Hidden = true
	}
}

func (r *renderer) MinSize() fyne.Size { return r.slider.MinSize() }

func (r *renderer) Refresh() {
	s := r.slider
	disabled := s.Disabled()
	r.track.FillColor = ftheme.Color(ftheme.ColorNameInputBackground)
	r.tickColor = withAlpha(ftheme.Color(ftheme.ColorNamePlaceHolder), 0x80)
	for _, tick := range r.ticks {
		tick.StrokeColor = r.tickColor
	}
	r.center.StrokeColor = ftheme.Color(ftheme.ColorNamePlaceHolder)
	r.fill.FillColor = withAlpha(ftheme.Color(ftheme.ColorNamePrimary), 0xb0)
	endColor := func(dir int) fyne.ThemeColorName {
		switch {
		case disabled:
			return ftheme.ColorNameDisabled
		case s.hovering && s.endAt(s.hoverX) == dir:
			return ftheme.ColorNamePrimary
		}
		return ftheme.ColorNamePlaceHolder
	}
	r.less.Resource = ftheme.NewColoredResource(ftheme.NavigateBackIcon(), endColor(-1))
	r.more.Resource = ftheme.NewColoredResource(ftheme.NavigateNextIcon(), endColor(1))
	thumb := ftheme.Color(ftheme.ColorNameForeground)
	if disabled {
		thumb = ftheme.Color(ftheme.ColorNameDisabled)
	}
	r.thumb.FillColor = thumb
	r.thumb.StrokeWidth = 0
	if s.focused && !disabled {
		r.thumb.StrokeColor, r.thumb.StrokeWidth = ftheme.Color(ftheme.ColorNamePrimary), 2
	}
	for _, grip := range r.grips {
		grip.StrokeColor = ftheme.Color(ftheme.ColorNameBackground)
	}
	r.Layout(s.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}

func (r *renderer) Objects() []fyne.CanvasObject {
	if r.objects == nil {
		objs := []fyne.CanvasObject{r.track}
		for _, tick := range r.ticks {
			objs = append(objs, tick)
		}
		objs = append(objs, r.fill, r.center, r.less, r.more, r.thumb)
		for _, grip := range r.grips {
			objs = append(objs, grip)
		}
		r.objects = objs
	}
	return r.objects
}

func (*renderer) Destroy() {}

func withAlpha(value color.Color, alpha uint8) color.Color {
	c := color.NRGBAModel.Convert(value).(color.NRGBA)
	c.A = uint8(uint16(c.A) * uint16(alpha) / 0xff)
	return c
}
