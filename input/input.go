// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package input provides text entries with validation styling, numeric parsing,
// and increment/decrement steppers.
package input

import (
	"errors"
	"image/color"
	"math"
	"strconv"
	stdstrings "strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// ParseNumber reads a finite number typed with either decimal separator.
func ParseNumber(text string) (float64, error) {
	text = stdstrings.TrimSpace(text)
	if stdstrings.Contains(text, ",") && stdstrings.Contains(text, ".") ||
		stdstrings.Count(text, ",") > 1 || stdstrings.Count(text, ".") > 1 {
		return 0, errors.New(uistrings.L("Enter a valid number without thousands separators"))
	}
	value, err := strconv.ParseFloat(stdstrings.ReplaceAll(text, ",", "."), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, errors.New(uistrings.L("Enter a finite number"))
	}
	return value, nil
}

// SetErrorLabel updates label with err's message, or clears it when err is nil.
func SetErrorLabel(label *widget.Label, err error) {
	if err != nil {
		label.SetText(err.Error())
		return
	}
	label.SetText("")
}

// Entry extends widget.Entry with numeric/clock input filtering, shortcut
// forwarding, and clean validation borders.
type Entry struct {
	widget.Entry
	WindowShortcuts *fyne.ShortcutHandler
	numericInput    bool
	clockInput      bool
	allowNegative   bool
	validationStyle bool
}

// NewEntry creates a single-line Entry.
func NewEntry() *Entry {
	e := &Entry{}
	e.Wrapping = fyne.TextWrap(fyne.TextTruncateClip)
	e.ExtendBaseWidget(e)
	return e
}

// NewMultiLineEntry creates a multi-line Entry.
func NewMultiLineEntry() *Entry {
	e := NewEntry()
	e.MultiLine = true
	return e
}

func (e *Entry) SetNumericInput(allowNegative bool) {
	e.numericInput = true
	e.allowNegative = allowNegative
}

func (e *Entry) SetClockInput() { e.clockInput = true }

func (e *Entry) TypedRune(r rune) {
	if e.clockInput {
		if r >= '0' && r <= '9' || r == ':' {
			e.Entry.TypedRune(r)
		}
		return
	}
	if !e.numericInput {
		e.Entry.TypedRune(r)
		return
	}
	if r >= '0' && r <= '9' {
		e.Entry.TypedRune(r)
		return
	}
	selected := e.Entry.SelectedText()
	remaining := e.Text
	if selected != "" {
		remaining = stdstrings.Replace(remaining, selected, "", 1)
	}
	switch r {
	case '.', ',':
		if !stdstrings.ContainsAny(remaining, ".,") {
			e.Entry.TypedRune(r)
		}
	case '-':
		if !e.allowNegative || stdstrings.Contains(remaining, "-") {
			return
		}
		pos := e.Entry.CursorTextOffset()
		if selected != "" {
			pos = stdstrings.Index(e.Text, selected)
		}
		if pos == 0 {
			e.Entry.TypedRune(r)
		}
	}
}

func (e *Entry) TypedShortcut(shortcut fyne.Shortcut) {
	if custom, ok := shortcut.(*desktop.CustomShortcut); ok {
		if (custom.KeyName == fyne.KeyLeft || custom.KeyName == fyne.KeyRight) && custom.Modifier == fyne.KeyModifierShortcutDefault {
			e.Entry.TypedShortcut(shortcut)
			return
		}
		if e.WindowShortcuts != nil {
			e.WindowShortcuts.TypedShortcut(shortcut)
			return
		}
		if handler, ok := fyne.CurrentApp().Driver().CanvasForObject(e).(fyne.Shortcutable); ok {
			handler.TypedShortcut(shortcut)
		}
		return
	}
	e.Entry.TypedShortcut(shortcut)
}

// EntryContent enables quiet validation styling on Entry or widget.Entry.
func EntryContent(entry fyne.CanvasObject) fyne.CanvasObject {
	switch v := entry.(type) {
	case *Entry:
		v.validationStyle = true
		v.Refresh()
		return v
	case *widget.Entry:
		return container.NewThemeOverride(entry, entryTheme{entry: v})
	}
	return entry
}

type entryTheme struct {
	theme.AppTheme
	entry *widget.Entry
}

var emptyValidationIcon = fyne.NewStaticResource("entry-valid.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"></svg>`))

func (c entryTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameInputBorder && c.invalid() {
		return 2
	}
	if c.entry != nil && c.entry.Icon == nil && !c.entry.Password && (name == ftheme.SizeNameInlineIcon || name == ftheme.SizeNameLineSpacing) {
		return 0
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}

func (c entryTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	if name == ftheme.IconNameConfirm || name == ftheme.IconNameError {
		return emptyValidationIcon
	}
	return c.AppTheme.Icon(name)
}

func (c entryTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if c.invalid() && (name == ftheme.ColorNameInputBorder || name == ftheme.ColorNamePrimary || name == ftheme.ColorNameError) {
		return c.AppTheme.Color(theme.InputErrorColor, variant)
	}
	return c.AppTheme.Color(name, variant)
}

func (c entryTheme) invalid() bool {
	return c.entry != nil && !c.entry.Disabled() && c.entry.Validator != nil && c.entry.Validator(c.entry.Text) != nil
}

// EntryDecorator lets external skins add optional visual layers inside Entry.
type EntryDecorator interface {
	Objects() []fyne.CanvasObject
	Layout(size fyne.Size)
	Refresh()
}

var (
	entryDecMu      sync.RWMutex
	entryDecorators = map[theme.SkinID]func(*Entry) EntryDecorator{}
)

// RegisterEntryDecorator registers an optional EntryDecorator for skinID.
func RegisterEntryDecorator(skinID theme.SkinID, factory func(*Entry) EntryDecorator) {
	entryDecMu.Lock()
	defer entryDecMu.Unlock()
	if factory == nil {
		delete(entryDecorators, skinID)
		return
	}
	entryDecorators[skinID] = factory
}

func currentEntryDecorator(e *Entry) EntryDecorator {
	entryDecMu.RLock()
	f := entryDecorators[theme.CurrentSkin()]
	entryDecMu.RUnlock()
	if f == nil {
		return nil
	}
	return f(e)
}

func (e *Entry) CreateRenderer() fyne.WidgetRenderer {
	return &entryPresentationRenderer{
		WidgetRenderer:   e.Entry.CreateRenderer(),
		entry:            e,
		validationBorder: canvas.NewRectangle(color.Transparent),
		decorators:       map[theme.SkinID]EntryDecorator{},
	}
}

type entryPresentationRenderer struct {
	fyne.WidgetRenderer
	entry            *Entry
	validationBorder *canvas.Rectangle
	decorators       map[theme.SkinID]EntryDecorator
}

func (r *entryPresentationRenderer) activeDecorator() EntryDecorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentEntryDecorator(r.entry)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *entryPresentationRenderer) withoutValidationUI(refresh func()) {
	v := r.entry.Entry.Validator
	r.entry.Entry.Validator = nil
	refresh()
	r.entry.Entry.Validator = v
}

func (r *entryPresentationRenderer) Layout(size fyne.Size) {
	if d := r.activeDecorator(); d != nil {
		d.Layout(size)
	}
	if r.entry.validationStyle {
		r.withoutValidationUI(func() { r.WidgetRenderer.Layout(size) })
		r.preserveEntryInset()
		r.layoutValidationBorder(size)
		return
	}
	r.WidgetRenderer.Layout(size)
}

func (r *entryPresentationRenderer) MinSize() fyne.Size {
	if !r.entry.validationStyle {
		return r.WidgetRenderer.MinSize()
	}
	var size fyne.Size
	r.withoutValidationUI(func() { size = r.WidgetRenderer.MinSize() })
	return size
}

func (r *entryPresentationRenderer) Objects() []fyne.CanvasObject {
	objs := r.WidgetRenderer.Objects()
	if d := r.activeDecorator(); d != nil {
		frame := min(2, len(objs))
		objs = append(append(append([]fyne.CanvasObject(nil), objs[:frame]...), d.Objects()...), objs[frame:]...)
	}
	if !r.entry.validationStyle {
		return objs
	}
	return append(objs, r.validationBorder)
}

func (r *entryPresentationRenderer) Refresh() {
	if d := r.activeDecorator(); d != nil {
		d.Refresh()
	}
	if !r.entry.validationStyle {
		r.WidgetRenderer.Refresh()
		r.WidgetRenderer.Layout(r.entry.Size())
		return
	}
	r.withoutValidationUI(func() {
		r.WidgetRenderer.Refresh()
		r.WidgetRenderer.Layout(r.entry.Size())
	})
	r.preserveEntryInset()
	r.layoutValidationBorder(r.entry.Size())
}

func (r *entryPresentationRenderer) preserveEntryInset() {
	e := &r.entry.Entry
	if e.Validator == nil {
		return
	}
	th := fyne.CurrentApp().Settings().Theme()
	extra := float32(0)
	if e.Icon != nil || e.Password {
		extra += th.Size(ftheme.SizeNameInlineIcon) + th.Size(ftheme.SizeNameLineSpacing)
	}
	if e.ActionItem == nil {
		extra += th.Size(ftheme.SizeNameInnerPadding)
	}
	if extra <= 0 {
		return
	}
	objs := r.WidgetRenderer.Objects()
	if len(objs) < 3 {
		return
	}
	content := objs[2]
	sz := content.Size()
	content.Resize(fyne.NewSize(max(0, sz.Width-extra), sz.Height))
}

func (r *entryPresentationRenderer) layoutValidationBorder(size fyne.Size) {
	b := r.validationBorder
	if b == nil {
		return
	}
	e := &r.entry.Entry
	if e.Disabled() || e.Validator == nil || e.Validator(e.Text) == nil {
		b.StrokeWidth = 0
		b.StrokeColor = color.Transparent
		b.Hide()
		return
	}
	b.StrokeColor = ftheme.Color(theme.InputErrorColor)
	b.StrokeWidth = tokens.StrokeEmphasis
	b.CornerRadius = fyne.CurrentApp().Settings().Theme().Size(ftheme.SizeNameInputRadius)
	b.FillColor = color.Transparent
	b.Resize(fyne.NewSize(max(0, size.Width-2.5), max(0, size.Height-2.5)))
	b.Move(fyne.NewPos(1, 1))
	b.Show()
}

const (
	stepperButtonWidth = 28
	stepperEntryWidth  = 96
	stepperHeight      = 36
)

// Stepper arranges a field between decrement and increment buttons.
type Stepper struct {
	control *fyne.Container
	content *fyne.Container
}

// NewStepper creates a Stepper around entry with optional trailing suffix label.
func NewStepper(entry fyne.CanvasObject, decrease, increase *button.Button, entryWidth float32, suffix string) *Stepper {
	st := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(stepperButtonWidth, stepperHeight), decrease),
		container.NewGridWrap(fyne.NewSize(entryWidth, stepperHeight), entry),
		container.NewGridWrap(fyne.NewSize(stepperButtonWidth, stepperHeight), increase),
	)
	content := st
	if suffix != "" {
		content = container.NewHBox(st, widget.NewLabel(suffix))
	}
	return &Stepper{control: st, content: content}
}

func (s *Stepper) Content() fyne.CanvasObject { return s.content }
func (s *Stepper) ControlWidth() float32      { return s.control.MinSize().Width }

// NumberStepper is a bounded numeric input with − and + buttons.
type NumberStepper struct {
	entry              *Entry
	decrease, increase *button.Button
	content            fyne.CanvasObject
	minimum, maximum   float64
	value              float64
	enabled            bool
}

// NewNumberStepper creates a bounded NumberStepper.
func NewNumberStepper(value, step, minimum, maximum float64, suffix string, changed func(float64)) *NumberStepper {
	ns := &NumberStepper{entry: NewEntry(), minimum: minimum, maximum: maximum, value: value, enabled: true}
	ns.entry.SetNumericInput(false)
	ns.entry.Validator = ns.validate
	ns.entry.SetText(strconv.FormatFloat(value, 'f', -1, 64))
	ns.entry.OnChanged = func(text string) {
		if n, err := ns.parse(text); err == nil {
			ns.value = n
			if changed != nil {
				changed(n)
			}
		}
		ns.refresh()
	}
	ns.decrease = button.New("−", func() { ns.adjust(-step) })
	ns.increase = button.New("+", func() { ns.adjust(step) })
	ns.content = NewStepper(EntryContent(ns.entry), ns.decrease, ns.increase, stepperEntryWidth, suffix).Content()
	ns.refresh()
	return ns
}

func (ns *NumberStepper) Content() fyne.CanvasObject { return ns.content }
func (ns *NumberStepper) Value() float64             { return ns.value }

func (ns *NumberStepper) SetEnabled(enabled bool) {
	ns.enabled = enabled
	if enabled {
		ns.entry.Enable()
	} else {
		ns.entry.Disable()
	}
	ns.refresh()
}

func (ns *NumberStepper) parse(text string) (float64, error) {
	n, err := ParseNumber(text)
	if err != nil {
		return 0, err
	}
	if n < ns.minimum || n > ns.maximum {
		return 0, errors.New(uistrings.L("Enter a value from {{.Minimum}} to {{.Maximum}}", map[string]any{
			"Minimum": strconv.FormatFloat(ns.minimum, 'f', -1, 64),
			"Maximum": strconv.FormatFloat(ns.maximum, 'f', -1, 64),
		}))
	}
	return n, nil
}

func (ns *NumberStepper) validate(text string) error {
	_, err := ns.parse(text)
	return err
}

func (ns *NumberStepper) adjust(delta float64) {
	n, err := ParseNumber(ns.entry.Text)
	if err != nil {
		n = ns.value
	}
	n = min(max(n+delta, ns.minimum), ns.maximum)
	ns.entry.SetText(strconv.FormatFloat(n, 'f', -1, 64))
}

func (ns *NumberStepper) refresh() {
	n, err := ParseNumber(ns.entry.Text)
	if err != nil {
		n = ns.value
	}
	if ns.enabled && n > ns.minimum {
		ns.decrease.Enable()
	} else {
		ns.decrease.Disable()
	}
	if ns.enabled && n < ns.maximum {
		ns.increase.Enable()
	} else {
		ns.increase.Disable()
	}
}
