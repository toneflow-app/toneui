// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package window provides window drag areas, custom title bars, caption
// controls, and minimum-size helpers.
package window

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
)

// TitleBarDecorator lets external skins add a gradient/chrome layer behind TitleBar.
type TitleBarDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size)
	Refresh()
}

var (
	tbDecMu      sync.RWMutex
	tbDecorators = map[theme.SkinID]func() TitleBarDecorator{}
)

// RegisterTitleBarDecorator registers an optional TitleBarDecorator for skinID.
func RegisterTitleBarDecorator(skinID theme.SkinID, factory func() TitleBarDecorator) {
	tbDecMu.Lock()
	defer tbDecMu.Unlock()
	if factory == nil {
		delete(tbDecorators, skinID)
		return
	}
	tbDecorators[skinID] = factory
}

func currentTitleBarDecorator() TitleBarDecorator {
	tbDecMu.RLock()
	f := tbDecorators[theme.CurrentSkin()]
	tbDecMu.RUnlock()
	if f == nil {
		return nil
	}
	return f()
}

// Actions holds window caption button callbacks.
type Actions struct {
	Minimize       func()
	ToggleMaximize func()
	Close          func()
}

const (
	buttonWidth  float32 = 46
	buttonHeight float32 = 32
	glyphSize    float32 = 10
)

var closeHover = color.NRGBA{R: 0xC4, G: 0x2B, B: 0x1C, A: 0xFF}

type buttonKind int

const (
	kindMinimize buttonKind = iota
	kindMaximize
	kindClose
)

// Controls holds minimize, maximize/restore, and close buttons.
type Controls struct {
	widget.BaseWidget
	actions   Actions
	buttons   [3]*captionButton
	maximized bool
}

func newControls() *Controls {
	c := &Controls{}
	for i := range c.buttons {
		c.buttons[i] = newCaptionButton(c, buttonKind(i))
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *Controls) setMaximized(maximized bool) {
	if c.maximized == maximized {
		return
	}
	c.maximized = maximized
	c.buttons[kindMaximize].Refresh()
}

func (c *Controls) CreateRenderer() fyne.WidgetRenderer {
	return &controlsRenderer{objects: []fyne.CanvasObject{c.buttons[0], c.buttons[1], c.buttons[2]}}
}

type controlsRenderer struct{ objects []fyne.CanvasObject }

func (r *controlsRenderer) Layout(size fyne.Size) {
	for i, b := range r.objects {
		b.Move(fyne.NewPos(float32(i)*buttonWidth, 0))
		b.Resize(fyne.NewSize(buttonWidth, size.Height))
	}
}

func (r *controlsRenderer) MinSize() fyne.Size {
	return fyne.NewSize(buttonWidth*float32(len(r.objects)), buttonHeight)
}

func (r *controlsRenderer) Refresh() {
	for _, b := range r.objects {
		b.Refresh()
	}
}

func (r *controlsRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (*controlsRenderer) Destroy()                       {}

type captionButton struct {
	widget.BaseWidget
	controls *Controls
	kind     buttonKind
	hovered  bool
}

func newCaptionButton(controls *Controls, kind buttonKind) *captionButton {
	b := &captionButton{controls: controls, kind: kind}
	b.ExtendBaseWidget(b)
	return b
}

func (b *captionButton) Tapped(*fyne.PointEvent) {
	a := b.controls.actions
	var fn func()
	switch b.kind {
	case kindMinimize:
		fn = a.Minimize
	case kindMaximize:
		fn = a.ToggleMaximize
	case kindClose:
		fn = a.Close
	}
	b.hovered = false
	b.Refresh()
	if fn != nil {
		fn()
	}
}

func (b *captionButton) MouseIn(*desktop.MouseEvent) { b.hovered = true; b.Refresh() }
func (*captionButton) MouseMoved(*desktop.MouseEvent) {
}
func (b *captionButton) MouseOut() { b.hovered = false; b.Refresh() }

func (b *captionButton) AccessibilityLabel() string {
	switch b.kind {
	case kindMinimize:
		return uistrings.L("Minimize")
	case kindMaximize:
		if b.controls.maximized {
			return uistrings.L("Restore")
		}
		return uistrings.L("Maximize")
	default:
		return uistrings.L("Close")
	}
}

func (b *captionButton) CreateRenderer() fyne.WidgetRenderer {
	r := &captionButtonRenderer{button: b, background: canvas.NewRectangle(nil)}
	for i := range r.lines {
		r.lines[i] = canvas.NewLine(nil)
		r.lines[i].StrokeWidth = 1
	}
	r.square = canvas.NewRectangle(nil)
	r.square.StrokeWidth = 1
	r.Refresh()
	return r
}

type captionButtonRenderer struct {
	button     *captionButton
	background *canvas.Rectangle
	lines      [2]*canvas.Line
	square     *canvas.Rectangle
}

func (r *captionButtonRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	g := glyphSize
	origin := fyne.NewPos((size.Width-g)/2, (size.Height-g)/2)
	switch r.button.kind {
	case kindMinimize:
		y := origin.Y + g/2
		r.lines[0].Position1 = fyne.NewPos(origin.X, y)
		r.lines[0].Position2 = fyne.NewPos(origin.X+g, y)
	case kindMaximize:
		if !r.button.controls.maximized {
			r.square.Move(origin)
			r.square.Resize(fyne.NewSize(g, g))
			break
		}
		off := g / 5
		r.square.Move(fyne.NewPos(origin.X, origin.Y+off))
		r.square.Resize(fyne.NewSize(g-off, g-off))
		corner := fyne.NewPos(origin.X+g, origin.Y)
		r.lines[0].Position1 = fyne.NewPos(origin.X+off, origin.Y)
		r.lines[0].Position2 = corner
		r.lines[1].Position1 = corner
		r.lines[1].Position2 = fyne.NewPos(corner.X, origin.Y+g-off)
	case kindClose:
		r.lines[0].Position1 = origin
		r.lines[0].Position2 = origin.Add(fyne.NewPos(g, g))
		r.lines[1].Position1 = origin.Add(fyne.NewPos(0, g))
		r.lines[1].Position2 = origin.Add(fyne.NewPos(g, 0))
	}
}

func (*captionButtonRenderer) MinSize() fyne.Size { return fyne.NewSize(buttonWidth, buttonHeight) }

func (r *captionButtonRenderer) Refresh() {
	b := r.button
	cur := b.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	glyph := cur.Color(ftheme.ColorNameForeground, variant)
	r.background.FillColor = color.Transparent
	if b.hovered {
		r.background.FillColor = cur.Color(ftheme.ColorNameHover, variant)
		if b.kind == kindClose {
			r.background.FillColor = closeHover
			glyph = color.White
		}
	}
	for _, line := range r.lines {
		line.StrokeColor = glyph
	}
	r.square.StrokeColor = glyph
	r.square.FillColor = color.Transparent
	r.Layout(b.Size())
	canvas.Refresh(b)
}

func (r *captionButtonRenderer) Objects() []fyne.CanvasObject {
	switch r.button.kind {
	case kindMinimize:
		return []fyne.CanvasObject{r.background, r.lines[0]}
	case kindMaximize:
		if r.button.controls.maximized {
			return []fyne.CanvasObject{r.background, r.square, r.lines[0], r.lines[1]}
		}
		return []fyne.CanvasObject{r.background, r.square}
	default:
		return []fyne.CanvasObject{r.background, r.lines[0], r.lines[1]}
	}
}

func (*captionButtonRenderer) Destroy() {}

// TitleBar joins an in-window menu bar and window caption buttons in one row.
type TitleBar struct {
	widget.BaseWidget
	menu     fyne.CanvasObject
	controls *Controls
	mutex    sync.Mutex
	drag     fyne.Position
	maximize fyne.Position
	shown    bool
}

// NewTitleBar creates a TitleBar around menu.
func NewTitleBar(menu fyne.CanvasObject) *TitleBar {
	bar := &TitleBar{menu: menu, controls: newControls()}
	bar.controls.Hide()
	bar.ExtendBaseWidget(bar)
	return bar
}

func (bar *TitleBar) ShowControls(actions Actions) {
	bar.controls.actions = actions
	bar.controls.Show()
	bar.mutex.Lock()
	bar.shown = true
	bar.mutex.Unlock()
	bar.Refresh()
}

func (bar *TitleBar) SetMaximized(maximized bool) { bar.controls.setMaximized(maximized) }

func (bar *TitleBar) DragsWindow(pos fyne.Position) bool {
	bar.mutex.Lock()
	defer bar.mutex.Unlock()
	return bar.shown && pos.Y >= 0 && pos.Y < bar.Size().Height && pos.X >= bar.drag.X && pos.X < bar.drag.Y
}

func (bar *TitleBar) OnMaximizeButton(pos fyne.Position) bool {
	bar.mutex.Lock()
	defer bar.mutex.Unlock()
	return bar.shown && pos.Y >= 0 && pos.Y < bar.Size().Height && pos.X >= bar.maximize.X && pos.X < bar.maximize.Y
}

func (bar *TitleBar) ToggleMaximize() {
	bar.SetMaximizeHovered(false)
	if fn := bar.controls.actions.ToggleMaximize; fn != nil {
		fn()
	}
}

func (bar *TitleBar) SetMaximizeHovered(hovered bool) {
	b := bar.controls.buttons[kindMaximize]
	if b.hovered == hovered {
		return
	}
	b.hovered = hovered
	b.Refresh()
}

func (bar *TitleBar) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameBackground))
	return &titleBarRenderer{bar: bar, background: bg, decorators: map[theme.SkinID]TitleBarDecorator{}}
}

type titleBarRenderer struct {
	bar        *TitleBar
	background *canvas.Rectangle
	decorators map[theme.SkinID]TitleBarDecorator
}

func (r *titleBarRenderer) activeDecorator() TitleBarDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentTitleBarDecorator()
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *titleBarRenderer) Layout(size fyne.Size) {
	bar := r.bar
	r.background.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(size)
	}
	mw := min(bar.menu.MinSize().Width, size.Width)
	bar.menu.Move(fyne.NewPos(0, 0))
	bar.menu.Resize(fyne.NewSize(mw, size.Height))
	end := size.Width
	maxPos := fyne.Position{}
	if bar.controls.Visible() {
		cs := bar.controls.MinSize()
		end = max(mw, size.Width-cs.Width)
		bar.controls.Move(fyne.NewPos(end, 0))
		bar.controls.Resize(fyne.NewSize(size.Width-end, size.Height))
		maxPos = fyne.NewPos(end+buttonWidth, end+2*buttonWidth)
	}
	bar.mutex.Lock()
	bar.drag = fyne.NewPos(mw, end)
	bar.maximize = maxPos
	bar.mutex.Unlock()
}

func (r *titleBarRenderer) MinSize() fyne.Size {
	m := r.bar.menu.MinSize()
	if !r.bar.controls.Visible() {
		return m
	}
	c := r.bar.controls.MinSize()
	return fyne.NewSize(m.Width+c.Width, max(m.Height, c.Height))
}

func (r *titleBarRenderer) Refresh() {
	r.background.FillColor = r.bar.Theme().Color(ftheme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant())
	r.background.Refresh()
	if d := r.activeDecorator(); d != nil {
		d.Refresh()
	}
	r.Layout(r.bar.Size())
	canvas.Refresh(r.bar)
}

func (r *titleBarRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.background}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	return append(objs, r.bar.menu, r.bar.controls)
}

func (*titleBarRenderer) Destroy() {}

// DragArea lets empty space around content drag its window.
type DragArea struct {
	widget.BaseWidget
	content fyne.CanvasObject
	drag    func()
}

// NewDragArea wraps content in a window drag area.
func NewDragArea(content fyne.CanvasObject) *DragArea {
	a := &DragArea{content: content}
	a.ExtendBaseWidget(a)
	return a
}

func (a *DragArea) SetDrag(drag func()) {
	a.drag = drag
	a.Refresh()
}

func (a *DragArea) MouseDown(event *desktop.MouseEvent) {
	if event.Button == desktop.MouseButtonPrimary && a.drag != nil {
		a.drag()
	}
}

func (*DragArea) MouseUp(*desktop.MouseEvent) {}

func (a *DragArea) CreateRenderer() fyne.WidgetRenderer {
	if a.content == nil {
		return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
	}
	return widget.NewSimpleRenderer(container.NewMax(a.content))
}

func (a *DragArea) MinSize() fyne.Size {
	if a.content == nil {
		return fyne.NewSize(0, 0)
	}
	return a.content.MinSize()
}

const (
	defaultWindowMaxWidth  float32 = 1320
	defaultWindowMaxHeight float32 = 860
	defaultWindowInset     float32 = 32
)

// ConstrainedSize returns a comfortable window size clamped to available space.
func ConstrainedSize(available fyne.Size) fyne.Size {
	return fyne.NewSize(
		max(1, min(defaultWindowMaxWidth, available.Width-defaultWindowInset)),
		max(1, min(defaultWindowMaxHeight, available.Height-defaultWindowInset)),
	)
}

// WithMinSize wraps content with a minimum size layout. When fit is true the
// minimum expands to accommodate content's own MinSize.
func WithMinSize(content fyne.CanvasObject, size fyne.Size, fit bool) fyne.CanvasObject {
	if size.Width <= 0 && size.Height <= 0 {
		return content
	}
	return container.New(minSizeLayout{size: size, fit: fit}, content)
}

type minSizeLayout struct {
	size fyne.Size
	fit  bool
}

func (l minSizeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Move(fyne.NewPos(0, 0))
		obj.Resize(size)
	}
}

func (l minSizeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	sz := l.size
	if l.fit {
		for _, obj := range objects {
			sz = sz.Max(obj.MinSize())
		}
	}
	return sz
}
