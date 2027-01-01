// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package parameter pairs sliders or jog sliders with editable numeric fields.
package parameter

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/jogslider"
	"github.com/toneflow-app/toneui/slider"
)

const (
	// LabelWidth aligns the sliders of inline parameter groups.
	LabelWidth       float32 = 76
	valueWidth       float32 = 84
	inlineValueWidth float32 = 60
	jogNudges                = 20
)

// Parameter is a labeled slider paired with an editable value field.
type Parameter struct {
	Row     fyne.CanvasObject
	slider  *slider.Slider
	entry   *input.Entry
	format  func(float64) string
	parse   func(string) (float64, bool)
	changed func(float64)
	syncing bool
}

// New stacks the label above the slider and its value field.
func New(label string, minimum, maximum, step, value float64, format func(float64) string,
	parse func(string) (float64, bool), changed func(float64)) *Parameter {
	p := &Parameter{
		slider:  slider.New(minimum, maximum),
		entry:   input.NewEntry(),
		format:  format,
		parse:   parse,
		changed: changed,
	}
	p.slider.Step = step
	p.slider.SetValue(value)
	p.entry.SetText(format(p.slider.Value))
	p.slider.OnChanged = func(v float64) {
		if p.syncing {
			return
		}
		p.syncing = true
		p.entry.SetText(format(v))
		p.syncing = false
		if changed != nil {
			changed(v)
		}
	}
	p.entry.OnChanged = func(text string) {
		if p.syncing {
			return
		}
		parsed, ok := parse(text)
		if !ok || parsed < minimum || parsed > maximum {
			return
		}
		p.syncing = true
		p.slider.SetValue(parsed)
		p.syncing = false
		if changed != nil {
			changed(parsed)
		}
	}
	p.entry.OnSubmitted = func(string) {
		p.syncing = true
		p.entry.SetText(format(p.slider.Value))
		p.syncing = false
	}
	field := container.NewGridWrap(fyne.NewSize(valueWidth, p.entry.MinSize().Height), p.entry)
	sliderRow := container.NewBorder(nil, nil, nil, field, container.NewVBox(layout.NewSpacer(), p.slider, layout.NewSpacer()))
	p.Row = container.NewVBox(widget.NewLabel(label), container.New(layout.NewCustomPaddedLayout(-10, 0, 0, 0), sliderRow))
	return p
}

// NewInline places label, slider, and value field on one row.
func NewInline(labelWidth float32, label string, minimum, maximum, step, value float64,
	format func(float64) string, parse func(string) (float64, bool), changed func(float64)) *Parameter {
	p := New(label, minimum, maximum, step, value, format, parse, changed)
	p.Row, _ = inlineRow(labelWidth, label, p.slider, p.entry)
	return p
}

func (p *Parameter) Set(value float64) {
	p.syncing = true
	p.slider.SetValue(value)
	p.entry.SetText(p.format(p.slider.Value))
	p.syncing = false
}

func (p *Parameter) SetMaximum(maximum float64) {
	p.slider.Max = maximum
	p.slider.Refresh()
}

func (p *Parameter) SetEnabled(enabled bool) {
	if enabled {
		p.slider.Enable()
		p.entry.Enable()
	} else {
		p.slider.Disable()
		p.entry.Disable()
	}
}

func (p *Parameter) Entry() *input.Entry { return p.entry }

func inlineRow(labelWidth float32, label string, ctrl fyne.CanvasObject, entry *input.Entry) (fyne.CanvasObject, *widget.Label) {
	field := container.NewGridWrap(fyne.NewSize(inlineValueWidth, entry.MinSize().Height), entry)
	text := widget.NewLabel(label)
	width := max(labelWidth, text.MinSize().Width)
	name := container.New(&fixedWidthLayout{width}, container.NewVBox(layout.NewSpacer(), text, layout.NewSpacer()))
	return container.NewBorder(nil, nil, name, field, container.NewVBox(layout.NewSpacer(), ctrl, layout.NewSpacer())), text
}

type fixedWidthLayout struct{ width float32 }

func (f *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	h := float32(0)
	for _, obj := range objects {
		h = max(h, obj.MinSize().Height)
	}
	return fyne.NewSize(f.width, h)
}

func (f *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Resize(fyne.NewSize(f.width, size.Height))
	}
}

// Jog edits a value with a minimum and no maximum using a self-centering JogSlider.
type Jog struct {
	Row     fyne.CanvasObject
	slider  *jogslider.JogSlider
	label   *widget.Label
	entry   *input.Entry
	value   float64
	base    float64
	minimum float64
	span    float64
	step    float64
	format  func(float64) string
	parse   func(string) (float64, bool)
	changed func(float64)
	syncing bool
}

// NewJog builds an inline jog parameter row.
func NewJog(labelWidth float32, label string, minimum, span, step, value float64,
	format func(float64) string, parse func(string) (float64, bool), changed func(float64)) *Jog {
	j := &Jog{
		slider:  jogslider.New(),
		entry:   input.NewEntry(),
		value:   value,
		base:    value,
		minimum: minimum,
		span:    span,
		step:    step,
		format:  format,
		parse:   parse,
		changed: changed,
	}
	j.entry.SetText(format(value))
	j.slider.OnChanged = func(offset float64) {
		if !j.syncing {
			j.update(j.base + offset*j.span)
		}
	}
	j.slider.OnChangeEnded = func(float64) { j.base = j.value }
	j.slider.OnNudge = func(dir int) {
		j.update(j.value + float64(dir)*j.span/jogNudges)
		j.base = j.value
	}
	j.entry.OnChanged = func(text string) {
		if j.syncing {
			return
		}
		parsed, ok := parse(text)
		if !ok || parsed < minimum {
			return
		}
		j.value, j.base = parsed, parsed
		if changed != nil {
			changed(parsed)
		}
	}
	j.entry.OnSubmitted = func(string) { j.showValue() }
	j.Row, j.label = inlineRow(labelWidth, label, j.slider, j.entry)
	return j
}

func (j *Jog) update(value float64) {
	if j.step > 0 {
		value = math.Round(value/j.step) * j.step
	}
	value = max(j.minimum, value)
	if value == j.value {
		return
	}
	j.value = value
	j.showValue()
	if j.changed != nil {
		j.changed(value)
	}
}

func (j *Jog) showValue() {
	j.syncing = true
	j.entry.SetText(j.format(j.value))
	j.syncing = false
}

func (j *Jog) Set(value float64) {
	j.value, j.base = value, value
	j.showValue()
}

func (j *Jog) SetEnabled(enabled bool) {
	if enabled {
		j.slider.Enable()
		j.entry.Enable()
	} else {
		j.slider.Disable()
		j.entry.Disable()
	}
}

func (j *Jog) Value() float64          { return j.value }
func (j *Jog) Entry() *input.Entry     { return j.entry }
func (j *Jog) SetLabel(label string)   { j.label.SetText(label) }
func (j *Jog) Label() string           { return j.label.Text }
func (j *Jog) Jog() *jogslider.JogSlider { return j.slider }
