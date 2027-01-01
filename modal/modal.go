// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package modal builds framed window modals, shared action footers, and
// blocking loading overlays.
package modal

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/separator"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
	"github.com/toneflow-app/toneui/window"
)

const (
	// ActionMinWidth is the shared minimum width of modal footer buttons.
	ActionMinWidth float32 = 112
	// ActionHeight is the shared height of modal footer buttons.
	ActionHeight float32 = 36

	actionBreathingRoom float32 = 12
	frameTop            float32 = 8
)

// Options configures optional modal frame chrome and layout details.
type Options struct {
	FooterSeparator  bool
	MinimumSize      fyne.Size
	FitContent       bool
	Subtitle         string
	ReadableSubtitle bool
	Decoration       fyne.CanvasObject
}

// Actions aligns footer buttons on the trailing edge with shared minimum size.
func Actions(leading fyne.CanvasObject, buttons ...*button.Button) *fyne.Container {
	row := container.NewHBox()
	for _, b := range buttons {
		if b == nil || !b.Visible() {
			continue
		}
		row.Add(container.New(actionLayout{}, b))
	}
	return container.NewBorder(nil, nil, leading, row)
}

type actionLayout struct{}

func (actionLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Move(fyne.NewPos(0, 0))
		obj.Resize(size)
	}
}

func (actionLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	w := ActionMinWidth
	for _, obj := range objects {
		w = max(w, obj.MinSize().Width+actionBreathingRoom)
	}
	return fyne.NewSize(w, ActionHeight)
}

// IconHeading pairs an optional icon with a heading label.
func IconHeading(icon fyne.Resource, label fyne.CanvasObject) fyne.CanvasObject {
	if icon == nil {
		return label
	}
	img := canvas.NewImageFromResource(icon)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSquareSize(22))
	return container.NewHBox(container.NewCenter(img), label)
}

// NewWindow frames modal content with a title bar, optional tools, and footer.
func NewWindow(title string, icon fyne.Resource, body, actions fyne.CanvasObject, dismiss func(), parent fyne.Window, tools ...fyne.CanvasObject) *widget.PopUp {
	return NewWindowWithOptions(title, icon, body, actions, dismiss, parent, Options{FooterSeparator: true}, tools...)
}

// NewWindowWithOptions frames modal content with custom Options.
func NewWindowWithOptions(title string, icon fyne.Resource, body, actions fyne.CanvasObject, dismiss func(), parent fyne.Window, options Options, tools ...fyne.CanvasObject) *widget.PopUp {
	content, hdr := newContent(title, icon, body, actions, dismiss, options, true, tools...)
	frame := &Frame{content: content, header: hdr}
	frame.ExtendBaseWidget(frame)
	return New(frame, parent)
}

// NewContent frames content for an OS window using native title/close chrome.
func NewContent(body, actions fyne.CanvasObject, options Options, tools ...fyne.CanvasObject) fyne.CanvasObject {
	content, _ := newContent("", nil, body, actions, nil, options, false, tools...)
	return window.WithMinSize(content, options.MinimumSize, options.FitContent)
}

func newContent(title string, icon fyne.Resource, body, actions fyne.CanvasObject, dismiss func(), options Options, onTitleBar bool, tools ...fyne.CanvasObject) (fyne.CanvasObject, fyne.CanvasObject) {
	macClose := onTitleBar && button.MacModalClose && dismiss != nil
	closeBtn := button.NewCloseThemed(dismiss, onTitleBar)
	var heading fyne.CanvasObject
	if title != "" {
		lbl := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		var headingTheme fyne.Theme = theme.TypeTheme{SizeValue: tokens.TextSizeHeading}
		if onTitleBar {
			headingTheme = theme.DarkChromeTheme(tokens.TextSizeHeading)
		}
		heading = container.NewThemeOverride(IconHeading(icon, lbl), headingTheme)
		if macClose {
			heading = container.NewHBox(container.NewCenter(button.NewMacClose(dismiss)), heading)
		}
	}
	if options.Subtitle != "" {
		sub := widget.NewLabel(options.Subtitle)
		sub.Importance = widget.LowImportance
		if options.ReadableSubtitle {
			sub.Importance = widget.MediumImportance
		}
		if heading == nil {
			heading = sub
		} else {
			heading = container.NewVBox(heading, container.New(layout.NewCustomPaddedLayout(-10, 0, 0, 0), sub))
		}
	}
	headerTools := append([]fyne.CanvasObject(nil), tools...)
	if dismiss != nil && !macClose {
		headerTools = append(headerTools, closeBtn)
	}
	if macClose && title == "" {
		cb := container.NewCenter(button.NewMacClose(dismiss))
		if heading == nil {
			heading = cb
		} else {
			heading = container.NewHBox(cb, heading)
		}
	}
	headerRow := container.NewBorder(nil, nil, heading, container.NewHBox(headerTools...))
	if options.Decoration != nil {
		headerRow.Add(options.Decoration)
	}
	var hdr fyne.CanvasObject = container.New(layout.NewCustomPaddedLayout(6, 8, 4, 4), headerRow)
	if onTitleBar {
		hdr = container.NewThemeOverride(hdr, theme.DarkChromeTheme(0))
	}
	if actions == nil {
		actions = Actions(nil)
	}
	footer := container.New(layout.NewCustomPaddedLayout(12, 4, 4, 4), actions)
	var footerContent fyne.CanvasObject = footer
	if options.FooterSeparator {
		footerContent = container.NewVBox(separator.New(), footer)
	}
	page := container.New(layout.NewCustomPaddedLayout(16, 16, 4, 4), body)
	return container.New(layout.NewCustomPaddedLayout(frameTop, 8, 16, 16), container.NewBorder(container.NewVBox(hdr, separator.New()), footerContent, nil, nil, page)), hdr
}

// FrameDecorator lets external skins draw title bars or header bands behind modal frames.
type FrameDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size, headerHeight float32)
	Refresh(border *canvas.Rectangle, hasHeader bool)
}

var (
	frameDecMu      sync.RWMutex
	frameDecorators = map[theme.SkinID]func() FrameDecorator{}
)

// RegisterFrameDecorator registers an optional FrameDecorator for skinID.
func RegisterFrameDecorator(skinID theme.SkinID, factory func() FrameDecorator) {
	frameDecMu.Lock()
	defer frameDecMu.Unlock()
	if factory == nil {
		delete(frameDecorators, skinID)
		return
	}
	frameDecorators[skinID] = factory
}

func currentFrameDecorator() FrameDecorator {
	frameDecMu.RLock()
	f := frameDecorators[theme.CurrentSkin()]
	frameDecMu.RUnlock()
	if f == nil {
		return nil
	}
	return f()
}

// Frame draws the subtle rounded outline around modal content.
type Frame struct {
	widget.BaseWidget
	content fyne.CanvasObject
	header  fyne.CanvasObject
}

// NewFrame wraps content in a modal Frame.
func NewFrame(content fyne.CanvasObject) *Frame {
	f := &Frame{content: content}
	f.ExtendBaseWidget(f)
	return f
}

func (f *Frame) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	border.StrokeWidth = tokens.StrokeHairline
	r := &frameRenderer{frame: f, border: border, decorators: map[theme.SkinID]FrameDecorator{}}
	r.Refresh()
	return r
}

type frameRenderer struct {
	frame      *Frame
	border     *canvas.Rectangle
	decorators map[theme.SkinID]FrameDecorator
}

func (r *frameRenderer) activeDecorator() FrameDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentFrameDecorator()
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *frameRenderer) Layout(size fyne.Size) {
	r.border.Resize(size)
	r.frame.content.Resize(size)
	if d := r.activeDecorator(); d != nil {
		hh := float32(0)
		if r.frame.header != nil {
			hh = frameTop + r.frame.header.Size().Height - tokens.StrokeHairline
		}
		d.Layout(size, max(0, hh))
	}
}

func (r *frameRenderer) MinSize() fyne.Size { return r.frame.content.MinSize() }

func (r *frameRenderer) Objects() []fyne.CanvasObject {
	var objs []fyne.CanvasObject
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	return append(objs, r.border, r.frame.content)
}

func (*frameRenderer) Destroy() {}

func (r *frameRenderer) Refresh() {
	r.border.StrokeColor = ftheme.Color(theme.PanelBorderColor)
	r.border.CornerRadius = tokens.RadiusSurface()
	if d := r.activeDecorator(); d != nil {
		d.Refresh(r.border, r.frame.header != nil)
	}
	r.border.Refresh()
	r.Layout(r.frame.Size())
	r.frame.content.Refresh()
}

type modalTheme struct{ theme.AppTheme }

func (m modalTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == ftheme.ColorNameShadow {
		return m.AppTheme.Color(theme.ModalBackdropColor, variant)
	}
	if name == ftheme.ColorNameOverlayBackground {
		return m.AppTheme.Color(theme.ModalSurfaceColor, variant)
	}
	return m.AppTheme.Color(name, variant)
}

// New applies the themed modal surface and backdrop to content.
func New(content fyne.CanvasObject, parent fyne.Window) *widget.PopUp {
	popup := widget.NewModalPopUp(content, parent.Canvas())
	container.NewThemeOverride(popup, modalTheme{})
	return popup
}

type loadingOverlayTheme struct{ modalTheme }

func (t loadingOverlayTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameModalBlurRadius {
		return 18
	}
	return t.modalTheme.Size(name)
}

// LoadingOverlay blocks a window with an indeterminate progress bar and
// optional cancel action.
type LoadingOverlay struct {
	popup        *widget.PopUp
	message      *widget.Label
	activity     *progress.Activity
	cancel       *button.Button
	cancelAction func()
	visible      bool
}

// NewLoadingOverlay creates a LoadingOverlay bound to c.
func NewLoadingOverlay(c fyne.Canvas) *LoadingOverlay {
	o := &LoadingOverlay{
		message:  widget.NewLabel(""),
		activity: progress.NewActivity(),
	}
	o.message.Alignment = fyne.TextAlignCenter
	o.message.TextStyle.Bold = true
	o.cancel = button.New(uistrings.L("Cancel"), func() {
		if o.cancelAction != nil {
			o.cancelAction()
		}
	})
	o.cancel.Importance = widget.LowImportance
	content := container.NewVBox(
		container.NewCenter(container.NewThemeOverride(o.message, theme.TypeTheme{SizeValue: tokens.TextSizeHeading})),
		container.NewCenter(o.activity),
		container.NewCenter(o.cancel),
	)
	surface := container.New(layout.NewCustomPaddedLayout(18, 22, 32, 32), content)
	o.popup = widget.NewModalPopUp(surface, c)
	container.NewThemeOverride(o.popup, loadingOverlayTheme{})
	return o
}

func (o *LoadingOverlay) Show(message string, cancel func()) {
	o.message.SetText(message)
	o.cancelAction = cancel
	if cancel == nil {
		o.cancel.Hide()
	} else {
		o.cancel.Show()
	}
	o.activity.Start()
	if !o.visible {
		o.popup.Show()
		o.visible = true
	}
}

func (o *LoadingOverlay) Hide() {
	o.activity.Stop()
	o.cancelAction = nil
	if o.visible {
		o.popup.Hide()
		o.visible = false
	}
}
