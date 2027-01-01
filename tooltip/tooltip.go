// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package tooltip provides nonblocking informational popups, delayed hover
// tooltips, and window-level tooltip layers.
package tooltip

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Informational overlays are UI-thread owned and never capture shortcut actions.
var informationalPopups = map[fyne.CanvasObject]bool{}

// MarkInformational marks overlay as nonblocking for shortcut handling.
func MarkInformational(overlay fyne.CanvasObject) {
	if overlay != nil {
		informationalPopups[overlay] = true
	}
}

// UnmarkInformational removes overlay from the nonblocking registry.
func UnmarkInformational(overlay fyne.CanvasObject) {
	delete(informationalPopups, overlay)
}

// InformationalPopup is a nonblocking overlay tracked separately from modal dialogs.
type InformationalPopup struct {
	*widget.PopUp
	overlay fyne.CanvasObject
}

// NewInformationalPopup wraps content in a nonblocking popup.
func NewInformationalPopup(content fyne.CanvasObject, c fyne.Canvas) *InformationalPopup {
	return &InformationalPopup{PopUp: widget.NewPopUp(content, c)}
}

// ShowAtPosition displays the popup and marks its overlay as nonblocking.
func (popup *InformationalPopup) ShowAtPosition(position fyne.Position) {
	before := map[fyne.CanvasObject]bool{}
	for _, overlay := range popup.Canvas.Overlays().List() {
		before[overlay] = true
	}
	popup.PopUp.ShowAtPosition(position)
	for _, overlay := range popup.Canvas.Overlays().List() {
		if !before[overlay] {
			popup.overlay = overlay
			informationalPopups[overlay] = true
		}
	}
}

// Hide removes the popup and unregisters its overlay.
func (popup *InformationalPopup) Hide() {
	popup.PopUp.Hide()
	delete(informationalPopups, popup.overlay)
	popup.overlay = nil
}

// HideInformationalPopup safely hides popup when non-nil.
func HideInformationalPopup(popup *InformationalPopup) {
	if popup != nil {
		popup.Hide()
	}
}

// HasBlockingOverlay reports whether c has any overlay other than informational popups.
func HasBlockingOverlay(c fyne.Canvas) bool {
	for _, overlay := range c.Overlays().List() {
		if !informationalPopups[overlay] {
			return true
		}
	}
	return false
}

// TooltipLayer draws hints inside window content without creating a Fyne overlay.
type TooltipLayer struct {
	widget.BaseWidget
	content fyne.CanvasObject
	hints   *fyne.Container
}

// NewTooltipLayer wraps window content so hover tooltips render without overlays.
func NewTooltipLayer(content fyne.CanvasObject) *TooltipLayer {
	layer := &TooltipLayer{content: content, hints: container.NewWithoutLayout()}
	layer.ExtendBaseWidget(layer)
	return layer
}

func (layer *TooltipLayer) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(layer.content, layer.hints))
}

func (layer *TooltipLayer) show(text string, anchor fyne.Position, windowSize fyne.Size) fyne.CanvasObject {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	background := canvas.NewRectangle(theme.Color(theme.ColorNameOverlayBackground))
	background.CornerRadius = theme.Size(theme.SizeNameInputRadius)
	hint := container.NewStack(background, container.NewPadded(label))
	size := hint.MinSize()
	hint.Resize(size)
	hint.Move(tooltipPosition(anchor, size, windowSize))
	layer.hints.Add(hint)
	return hint
}

func (layer *TooltipLayer) hide(hint fyne.CanvasObject) {
	layer.hints.Remove(hint)
}

const (
	tooltipShowDelay             = 500 * time.Millisecond
	tooltipPointerGap    float32 = 10
	tooltipPointerHeight float32 = 24
)

// HoverTooltip presents a delayed, nonblocking tooltip centered above the pointer.
type HoverTooltip struct {
	canvas          fyne.Canvas
	target          fyne.CanvasObject
	text            string
	pointer         fyne.Position
	hasPointer      bool
	popup           *InformationalPopup
	layer           *TooltipLayer
	hint            fyne.CanvasObject
	hoverTimer      *time.Timer
	hoverGeneration uint64
	hovering        bool
}

// NewHoverTooltip creates a delayed hover tooltip bound to target on c.
func NewHoverTooltip(c fyne.Canvas, target fyne.CanvasObject, text string) *HoverTooltip {
	return &HoverTooltip{canvas: c, target: target, text: text}
}

func (t *HoverTooltip) MouseIn(event *desktop.MouseEvent) {
	if t == nil {
		return
	}
	t.track(event)
	if t.hovering {
		return
	}
	t.hovering = true
	if t.text == "" || t.canvas == nil || t.target == nil {
		return
	}
	t.hoverGeneration++
	gen := t.hoverGeneration
	t.hoverTimer = time.AfterFunc(tooltipShowDelay, func() {
		fyne.Do(func() {
			if gen != t.hoverGeneration || !t.hovering || t.popup != nil || t.hint != nil {
				return
			}
			t.hoverTimer = nil
			t.show()
		})
	})
}

func (t *HoverTooltip) MouseMoved(event *desktop.MouseEvent) {
	if t != nil {
		t.track(event)
	}
}

func (t *HoverTooltip) track(event *desktop.MouseEvent) {
	if event != nil {
		t.pointer, t.hasPointer = event.AbsolutePosition, true
	}
}

func (t *HoverTooltip) MouseOut() { t.Hide() }

func (t *HoverTooltip) SetText(text string) {
	if t == nil || t.text == text {
		return
	}
	t.Hide()
	t.text = text
}

func (t *HoverTooltip) Text() string {
	if t == nil {
		return ""
	}
	return t.text
}

func (t *HoverTooltip) Hide() {
	if t == nil {
		return
	}
	t.hovering = false
	t.hoverGeneration++
	if t.hoverTimer != nil {
		t.hoverTimer.Stop()
		t.hoverTimer = nil
	}
	if t.layer != nil && t.hint != nil {
		t.layer.hide(t.hint)
	}
	t.layer, t.hint = nil, nil
	HideInformationalPopup(t.popup)
	t.popup = nil
}

func (t *HoverTooltip) show() {
	if layer, ok := t.canvas.Content().(*TooltipLayer); ok && t.canvas.Overlays().Top() == nil {
		t.layer = layer
		t.hint = layer.show(t.text, t.anchor(), t.canvas.Size())
		return
	}
	label := widget.NewLabel(t.text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	t.popup = NewInformationalPopup(label, t.canvas)
	t.popup.ShowAtPosition(tooltipPosition(t.anchor(), t.popup.MinSize(), t.canvas.Size()))
}

func (t *HoverTooltip) anchor() fyne.Position {
	if t.hasPointer {
		return t.pointer
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(t.target)
	return pos.AddXY(t.target.Size().Width/2, 0)
}

func tooltipPosition(anchor fyne.Position, size, canvasSize fyne.Size) fyne.Position {
	const margin float32 = 4
	pos := fyne.NewPos(anchor.X-size.Width/2, anchor.Y-tooltipPointerGap-size.Height)
	if pos.Y < margin {
		pos.Y = anchor.Y + tooltipPointerHeight
	}
	pos.X = max(margin, min(pos.X, canvasSize.Width-size.Width-margin))
	pos.Y = max(margin, min(pos.Y, canvasSize.Height-size.Height-margin))
	return pos
}
