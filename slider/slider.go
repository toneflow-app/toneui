// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package slider provides a rounded slider keeping native Fyne interaction.
package slider

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/theme"
)

// Slider keeps native interaction and rounds both track segments.
type Slider struct {
	widget.Slider
	OnKey func(*fyne.KeyEvent) bool
}

// New creates a Slider spanning minimum..maximum with step 1.
func New(minimum, maximum float64) *Slider {
	s := &Slider{}
	s.Min = minimum
	s.Max = maximum
	s.Step = 1
	s.ExtendBaseWidget(s)
	return s
}

func (s *Slider) TypedKey(event *fyne.KeyEvent) {
	if s.OnKey != nil && s.OnKey(event) {
		return
	}
	s.Slider.TypedKey(event)
}

func (s *Slider) CreateRenderer() fyne.WidgetRenderer {
	r := &roundedSliderRenderer{
		WidgetRenderer: s.Slider.CreateRenderer(),
		slider:         s,
	}
	r.roundTracks()
	return r
}

type roundedSliderRenderer struct {
	fyne.WidgetRenderer
	slider *Slider
}

func (r *roundedSliderRenderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	r.roundTracks()
}

func (r *roundedSliderRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	r.roundTracks()
}

func (r *roundedSliderRenderer) roundTracks() {
	trackIndex := 0
	for _, obj := range r.WidgetRenderer.Objects() {
		track, ok := obj.(*canvas.Rectangle)
		if !ok {
			continue
		}
		if trackIndex == 0 {
			if appTheme, ok := r.slider.Theme().(theme.Theme); ok {
				settings := fyne.CurrentApp().Settings()
				track.FillColor = appTheme.Color(theme.SliderTrackColor, settings.ThemeVariant())
			}
		}
		trackIndex++
		size := track.Size()
		if size.Width < 0 || size.Height < 0 {
			track.Resize(fyne.NewSize(max(0, size.Width), max(0, size.Height)))
			size = track.Size()
		}
		track.CornerRadius = max(0, min(size.Width, size.Height)/2)
		track.Refresh()
	}
}
