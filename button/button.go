// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package button provides toneui buttons with quiet outlines, shortcut routing,
// pointer cursors, tooltips, and close/help/choice variants.
package button

import (
	"image/color"
	"runtime"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
	"github.com/toneflow-app/toneui/tooltip"
)

// Decorator lets external skins add optional visual layers (such as sheens,
// highlights, or custom focus strokes) to Button renderers.
type Decorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size)
	Refresh(b *Button, outline *canvas.Rectangle)
}

// DecoratorFactory creates a Decorator for a Button renderer.
type DecoratorFactory func(b *Button) Decorator

var (
	decMu      sync.RWMutex
	decorators = map[theme.SkinID]DecoratorFactory{}
)

// RegisterDecorator registers an optional button Decorator for skinID.
func RegisterDecorator(skinID theme.SkinID, factory DecoratorFactory) {
	decMu.Lock()
	defer decMu.Unlock()
	if factory == nil {
		delete(decorators, skinID)
		return
	}
	decorators[skinID] = factory
}

func currentDecorator(b *Button) Decorator {
	decMu.RLock()
	factory := decorators[theme.CurrentSkin()]
	decMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory(b)
}

// ActionCursor returns a pointer cursor when enabled, or the default cursor.
func ActionCursor(enabled bool) desktop.Cursor {
	if enabled {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// Button extends widget.Button with shortcut routing, quiet control outlines,
// and an enabled-only pointer cursor.
type Button struct {
	widget.Button

	OnKey             func(*fyne.KeyEvent) bool
	AccessibilityText string
	Focused           bool
	ControlOutline    bool
	MenuItem          bool
	PointerOver       bool
}

// New creates a Button with text and tapped handler.
func New(text string, tapped func()) *Button {
	return NewWithIcon(text, nil, tapped)
}

// NewWithIcon creates a Button with text, icon, and tapped handler.
func NewWithIcon(text string, icon fyne.Resource, tapped func()) *Button {
	b := &Button{ControlOutline: true}
	b.Text, b.Icon, b.OnTapped = text, icon, tapped
	b.ExtendBaseWidget(b)
	return b
}

func (b *Button) AccessibilityLabel() string {
	if b.AccessibilityText != "" {
		return b.AccessibilityText
	}
	return b.Button.AccessibilityLabel()
}

func (b *Button) TypedKey(event *fyne.KeyEvent) {
	if b.OnKey != nil && b.OnKey(event) {
		return
	}
	b.Button.TypedKey(event)
}

func (b *Button) FocusGained() {
	b.Focused = true
	b.Button.FocusGained()
}

func (b *Button) FocusLost() {
	b.Focused = false
	b.Button.FocusLost()
}

func (b *Button) MouseIn(event *desktop.MouseEvent) {
	b.PointerOver = true
	b.Button.MouseIn(event)
}

func (b *Button) MouseOut() {
	b.PointerOver = false
	b.Button.MouseOut()
}

// SetControlOutline controls the resting outline used by secondary actions.
func (b *Button) SetControlOutline(visible bool) {
	b.ControlOutline = visible
	b.Refresh()
}

func (b *Button) Cursor() desktop.Cursor {
	return ActionCursor(!b.Disabled())
}

func (b *Button) CreateRenderer() fyne.WidgetRenderer {
	base := b.Button.CreateRenderer()
	outline := canvas.NewRectangle(nil)
	outline.FillColor = color.Transparent
	outline.StrokeWidth = tokens.StrokeFine / 2
	r := &buttonRenderer{button: b, base: base, outline: outline, decorators: map[theme.SkinID]Decorator{}}
	r.Refresh()
	return r
}

type buttonRenderer struct {
	button     *Button
	base       fyne.WidgetRenderer
	outline    *canvas.Rectangle
	decorators map[theme.SkinID]Decorator
}

func (r *buttonRenderer) activeDecorator() Decorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentDecorator(r.button)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *buttonRenderer) Layout(size fyne.Size) {
	r.base.Layout(size)
	r.outline.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(size)
	}
}

func (r *buttonRenderer) MinSize() fyne.Size { return r.base.MinSize() }

func (r *buttonRenderer) Refresh() {
	r.base.Refresh()
	name := theme.ControlBorderColor
	if r.button.Disabled() {
		name = ftheme.ColorNameDisabled
	} else if r.button.Focused {
		name = ftheme.ColorNamePrimary
	}
	r.outline.CornerRadius = ftheme.Size(ftheme.SizeNameButtonRadius)
	r.outline.StrokeColor = ftheme.Color(name)
	r.outline.StrokeWidth = tokens.StrokeFine / 2
	r.outline.Hidden = !r.button.ControlOutline
	if d := r.activeDecorator(); d != nil {
		d.Refresh(r.button, r.outline)
	}
	r.outline.Refresh()
	r.Layout(r.button.Size())
}

func (r *buttonRenderer) Objects() []fyne.CanvasObject {
	base := r.base.Objects()
	fill := min(2, len(base))
	objects := append([]fyne.CanvasObject(nil), base[:fill]...)
	if d := r.activeDecorator(); d != nil {
		objects = append(objects, d.Objects()...)
	}
	objects = append(objects, base[fill:]...)
	return append(objects, r.outline)
}

func (r *buttonRenderer) Destroy() { r.base.Destroy() }

// NewHelp creates a low-emphasis icon-only help button.
func NewHelp(tapped func()) *Button {
	b := NewWithIcon("", ftheme.HelpIcon(), tapped)
	b.Importance = widget.LowImportance
	b.SetControlOutline(false)
	return b
}

// TooltipButton is an icon button with an accessible name and a nonblocking hover hint.
type TooltipButton struct {
	Button
	hoverTooltip *tooltip.HoverTooltip
}

// NewTooltipButton creates an icon button with a delayed hover tooltip.
func NewTooltipButton(c fyne.Canvas, icon fyne.Resource, label string, tapped func()) *TooltipButton {
	b := &TooltipButton{}
	b.hoverTooltip = tooltip.NewHoverTooltip(c, b, label)
	b.Icon = icon
	b.OnTapped = func() {
		b.hoverTooltip.Hide()
		if tapped != nil {
			tapped()
		}
	}
	b.AccessibilityText = label
	b.ExtendBaseWidget(b)
	return b
}

func (b *TooltipButton) SetTooltipText(label string) {
	if b == nil {
		return
	}
	b.AccessibilityText = label
	b.hoverTooltip.SetText(label)
}

func (b *TooltipButton) TooltipText() string {
	if b == nil || b.hoverTooltip == nil {
		return ""
	}
	return b.hoverTooltip.Text()
}

func (b *TooltipButton) MouseIn(event *desktop.MouseEvent) {
	b.Button.MouseIn(event)
	if b.Disabled() {
		b.hoverTooltip.Hide()
		return
	}
	b.hoverTooltip.MouseIn(event)
}

func (b *TooltipButton) MouseMoved(event *desktop.MouseEvent) {
	b.Button.MouseMoved(event)
	b.hoverTooltip.MouseMoved(event)
}

func (b *TooltipButton) MouseOut() {
	b.Button.MouseOut()
	b.hoverTooltip.MouseOut()
}

// ChoiceDecorator lets external skins add optional layers behind a ChoiceButton's icon and arrow.
type ChoiceDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size)
	Refresh(b *ChoiceButton, background *canvas.Rectangle)
}

var (
	choiceDecMu      sync.RWMutex
	choiceDecorators = map[theme.SkinID]func(*ChoiceButton) ChoiceDecorator{}
)

// RegisterChoiceDecorator registers an optional ChoiceDecorator for skinID.
func RegisterChoiceDecorator(skinID theme.SkinID, factory func(*ChoiceButton) ChoiceDecorator) {
	choiceDecMu.Lock()
	defer choiceDecMu.Unlock()
	if factory == nil {
		delete(choiceDecorators, skinID)
		return
	}
	choiceDecorators[skinID] = factory
}

func currentChoiceDecorator(b *ChoiceButton) ChoiceDecorator {
	choiceDecMu.RLock()
	factory := choiceDecorators[theme.CurrentSkin()]
	choiceDecMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory(b)
}

// ChoiceButton is an icon with a drop-down arrow that opens a choice menu.
type ChoiceButton struct {
	widget.DisableableWidget
	icon    fyne.Resource
	active  bool
	hovered bool
	tapped  func(anchor fyne.CanvasObject)
	tooltip *tooltip.HoverTooltip
}

// NewChoiceButton returns a button that calls tapped with itself as anchor.
func NewChoiceButton(c fyne.Canvas, icon fyne.Resource, label string, tapped func(anchor fyne.CanvasObject)) *ChoiceButton {
	b := &ChoiceButton{icon: icon, tapped: tapped}
	b.tooltip = tooltip.NewHoverTooltip(c, b, label)
	b.ExtendBaseWidget(b)
	return b
}

func (b *ChoiceButton) SetActive(active bool) {
	b.active = active
	b.Refresh()
}

func (b *ChoiceButton) SetIcon(icon fyne.Resource) {
	b.icon = icon
	b.Refresh()
}

func (b *ChoiceButton) Active() bool              { return b.active }
func (b *ChoiceButton) SetTooltipText(lbl string) { b.tooltip.SetText(lbl) }
func (b *ChoiceButton) TooltipText() string       { return b.tooltip.Text() }

func (b *ChoiceButton) Tapped(*fyne.PointEvent) {
	b.tooltip.Hide()
	if !b.Disabled() && b.tapped != nil {
		b.tapped(b)
	}
}

func (b *ChoiceButton) Cursor() desktop.Cursor { return ActionCursor(!b.Disabled()) }

func (b *ChoiceButton) MouseIn(event *desktop.MouseEvent) {
	b.hovered = true
	if !b.Disabled() {
		b.tooltip.MouseIn(event)
	}
	b.Refresh()
}

func (b *ChoiceButton) MouseMoved(event *desktop.MouseEvent) { b.tooltip.MouseMoved(event) }

func (b *ChoiceButton) MouseOut() {
	b.hovered = false
	b.tooltip.MouseOut()
	b.Refresh()
}

func (b *ChoiceButton) MinSize() fyne.Size { return fyne.NewSize(56, 36) }

func (b *ChoiceButton) CreateRenderer() fyne.WidgetRenderer {
	r := &choiceButtonRenderer{
		button:     b,
		background: canvas.NewRectangle(color.Transparent),
		icon:       widget.NewIcon(b.icon),
		arrow:      widget.NewIcon(ftheme.MenuDropDownIcon()),
		decorators: map[theme.SkinID]ChoiceDecorator{},
	}
	r.background.CornerRadius = tokens.RadiusSmall()
	r.background.StrokeWidth = tokens.StrokeHairline
	r.Refresh()
	return r
}

type choiceButtonRenderer struct {
	button      *ChoiceButton
	background  *canvas.Rectangle
	icon, arrow *widget.Icon
	decorators  map[theme.SkinID]ChoiceDecorator
}

func (r *choiceButtonRenderer) activeDecorator() ChoiceDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentChoiceDecorator(r.button)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *choiceButtonRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.Layout(size)
	}
	const iconSize, arrowSize float32 = 18, 14
	total := iconSize + 4 + arrowSize
	left := (size.Width - total) / 2
	r.icon.Move(fyne.NewPos(left, (size.Height-iconSize)/2))
	r.icon.Resize(fyne.NewSquareSize(iconSize))
	r.arrow.Move(fyne.NewPos(left+iconSize+4, (size.Height-arrowSize)/2))
	r.arrow.Resize(fyne.NewSquareSize(arrowSize))
}

func (r *choiceButtonRenderer) MinSize() fyne.Size { return r.button.MinSize() }

func (r *choiceButtonRenderer) Refresh() {
	b := r.button
	r.background.CornerRadius = tokens.RadiusSmall()
	tint := ftheme.ColorNameForeground
	fill := ftheme.Color(ftheme.ColorNameButton)
	switch {
	case b.Disabled():
		tint = ftheme.ColorNameDisabled
	case b.active:
		tint = ftheme.ColorNamePrimary
		primary := color.NRGBAModel.Convert(ftheme.Color(ftheme.ColorNamePrimary)).(color.NRGBA)
		primary.A = 0x38
		if b.hovered {
			primary.A = 0x50
		}
		fill = primary
	case b.hovered:
		fill = ftheme.Color(ftheme.ColorNameHover)
	}
	r.background.FillColor = fill
	r.background.StrokeColor = ftheme.Color(theme.ControlBorderColor)
	if d := r.activeDecorator(); d != nil {
		d.Refresh(b, r.background)
	}
	r.icon.SetResource(ftheme.NewColoredResource(b.icon, tint))
	r.arrow.SetResource(ftheme.NewColoredResource(ftheme.MenuDropDownIcon(), tint))
	r.background.Refresh()
	r.Layout(b.Size())
}

func (r *choiceButtonRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.background}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.Objects()...)
	}
	return append(objs, r.icon, r.arrow)
}

func (*choiceButtonRenderer) Destroy() {}

const closeButtonDiameter float32 = 36

// NewClose creates a compact circular close button with a theme-aware outline.
func NewClose(tapped func()) fyne.CanvasObject { return NewCloseThemed(tapped, false) }

// NewCloseThemed draws the close button in dark-chrome colors when onChrome is true.
func NewCloseThemed(tapped func(), onChrome bool) fyne.CanvasObject {
	b := NewWithIcon("", ftheme.CancelIcon(), tapped)
	b.Importance = widget.LowImportance
	b.SetControlOutline(false)

	outline := &closeButtonOutline{}
	outline.ExtendBaseWidget(outline)
	styledButton := container.NewThemeOverride(b, closeButtonTheme{onChrome: onChrome})
	var styledOutline fyne.CanvasObject = outline
	if onChrome {
		styledOutline = container.NewThemeOverride(outline, theme.DarkChromeTheme(0))
	}
	return container.NewGridWrap(fyne.NewSquareSize(closeButtonDiameter), container.NewStack(styledButton, styledOutline))
}

type closeButtonTheme struct {
	theme.AppTheme
	onChrome bool
}

func (c closeButtonTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if c.onChrome {
		return theme.DarkChromeTheme(0).Color(name, variant)
	}
	return c.AppTheme.Color(name, variant)
}

func (closeButtonTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameButtonRadius {
		return closeButtonDiameter / 2
	}
	return theme.AppTheme{}.Size(name)
}

type closeButtonOutline struct{ widget.BaseWidget }

func (o *closeButtonOutline) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(color.Transparent)
	circle.StrokeWidth = tokens.StrokeHairline
	r := &closeButtonOutlineRenderer{outline: o, circle: circle}
	r.Refresh()
	return r
}

type closeButtonOutlineRenderer struct {
	outline *closeButtonOutline
	circle  *canvas.Circle
}

func (r *closeButtonOutlineRenderer) MinSize() fyne.Size {
	return fyne.NewSquareSize(closeButtonDiameter)
}

func (r *closeButtonOutlineRenderer) Layout(size fyne.Size) { r.circle.Resize(size) }

func (r *closeButtonOutlineRenderer) Refresh() {
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	r.circle.FillColor = color.Transparent
	r.circle.StrokeColor = r.outline.Theme().Color(ftheme.ColorNameInputBorder, variant)
	r.circle.StrokeWidth = tokens.StrokeHairline
	r.circle.Refresh()
	r.Layout(r.outline.Size())
}

func (r *closeButtonOutlineRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.circle}
}

func (*closeButtonOutlineRenderer) Destroy() {}

// MacModalClose reports whether modals use the macOS red close dot at the
// leading edge of their title row.
var MacModalClose = runtime.GOOS == "darwin"

const (
	macCloseDiameter float32 = 12
	macCloseTarget   float32 = 20
	macCloseGlyph    float32 = 3
)

var (
	macCloseFill   = color.NRGBA{R: 0xff, G: 0x5f, B: 0x57, A: 0xff}
	macCloseBorder = color.NRGBA{R: 0xe0, G: 0x44, B: 0x3e, A: 0xff}
	macCloseCross  = color.NRGBA{R: 0x4d, G: 0x00, B: 0x00, A: 0xd0}
)

// MacCloseButton is the red close dot used by macOS window headers.
type MacCloseButton struct {
	widget.BaseWidget
	tapped  func()
	hovered bool
}

// NewMacClose creates a macOS-style close button.
func NewMacClose(tapped func()) *MacCloseButton {
	b := &MacCloseButton{tapped: tapped}
	b.ExtendBaseWidget(b)
	return b
}

func (b *MacCloseButton) Tapped(*fyne.PointEvent) {
	if b.tapped != nil {
		b.tapped()
	}
}

func (b *MacCloseButton) MouseIn(*desktop.MouseEvent) { b.hovered = true; b.Refresh() }
func (*MacCloseButton) MouseMoved(*desktop.MouseEvent) {}
func (b *MacCloseButton) MouseOut()                    { b.hovered = false; b.Refresh() }
func (*MacCloseButton) AccessibilityLabel() string     { return uistrings.L("Close") }

func (b *MacCloseButton) CreateRenderer() fyne.WidgetRenderer {
	dot := canvas.NewCircle(macCloseFill)
	dot.StrokeColor, dot.StrokeWidth = macCloseBorder, tokens.StrokeHairline
	r := &macCloseRenderer{
		button: b,
		dot:    dot,
		cross:  [2]*canvas.Line{canvas.NewLine(macCloseCross), canvas.NewLine(macCloseCross)},
	}
	for _, line := range r.cross {
		line.StrokeWidth = 1.2
	}
	r.Refresh()
	return r
}

type macCloseRenderer struct {
	button *MacCloseButton
	dot    *canvas.Circle
	cross  [2]*canvas.Line
}

func (r *macCloseRenderer) Layout(size fyne.Size) {
	center := fyne.NewPos(size.Width/2, size.Height/2)
	radius := macCloseDiameter / 2
	r.dot.Move(center.SubtractXY(radius, radius))
	r.dot.Resize(fyne.NewSquareSize(macCloseDiameter))
	r.cross[0].Position1 = center.SubtractXY(macCloseGlyph, macCloseGlyph)
	r.cross[0].Position2 = center.AddXY(macCloseGlyph, macCloseGlyph)
	r.cross[1].Position1 = center.AddXY(-macCloseGlyph, macCloseGlyph)
	r.cross[1].Position2 = center.AddXY(macCloseGlyph, -macCloseGlyph)
}

func (*macCloseRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(macCloseTarget) }

func (r *macCloseRenderer) Refresh() {
	for _, line := range r.cross {
		line.Hidden = !r.button.hovered
		line.Refresh()
	}
	r.Layout(r.button.Size())
	r.dot.Refresh()
}

func (r *macCloseRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.dot, r.cross[0], r.cross[1]}
}

func (*macCloseRenderer) Destroy() {}
