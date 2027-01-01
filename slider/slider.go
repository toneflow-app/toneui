// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package slider provides a rounded slider keeping native Fyne interaction.
package slider

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/theme"
)

// Decorator lets external skins add optional layers under or over the thumb.
type Decorator interface {
	UnderThumb() []fyne.CanvasObject
	OverThumb() []fyne.CanvasObject
	Update(thumb *canvas.Circle)
}

var (
	decMu      sync.RWMutex
	decorators = map[theme.SkinID]func(*Slider) Decorator{}
)

// RegisterDecorator registers an optional slider Decorator for skinID.
func RegisterDecorator(skinID theme.SkinID, factory func(*Slider) Decorator) {
	decMu.Lock()
	defer decMu.Unlock()
	if factory == nil {
		delete(decorators, skinID)
		return
	}
	decorators[skinID] = factory
}

func currentDecorator(s *Slider) Decorator {
	decMu.RLock()
	factory := decorators[theme.CurrentSkin()]
	decMu.RUnlock()
	if factory == nil {
		return nil
	}
	return factory(s)
}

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
		decorators:     map[theme.SkinID]Decorator{},
	}
	r.roundTracks()
	r.updateDecorator()
	return r
}

type roundedSliderRenderer struct {
	fyne.WidgetRenderer
	slider     *Slider
	decorators map[theme.SkinID]Decorator
}

func (r *roundedSliderRenderer) activeDecorator() Decorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentDecorator(r.slider)
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *roundedSliderRenderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	r.roundTracks()
	r.updateDecorator()
}

func (r *roundedSliderRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	r.roundTracks()
	r.updateDecorator()
}

func (r *roundedSliderRenderer) Objects() []fyne.CanvasObject {
	base := r.WidgetRenderer.Objects()
	d := r.activeDecorator()
	if d == nil {
		return base
	}
	under := d.UnderThumb()
	over := d.OverThumb()
	objs := make([]fyne.CanvasObject, 0, len(base)+len(under)+len(over))
	for _, obj := range base {
		if _, isThumb := obj.(*canvas.Circle); isThumb {
			objs = append(objs, under...)
		}
		objs = append(objs, obj)
	}
	return append(objs, over...)
}

func (r *roundedSliderRenderer) updateDecorator() {
	d := r.activeDecorator()
	if d == nil {
		return
	}
	var thumb *canvas.Circle
	for _, obj := range r.WidgetRenderer.Objects() {
		if c, ok := obj.(*canvas.Circle); ok {
			thumb = c
			break
		}
	}
	d.Update(thumb)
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
