// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package progress renders determinate, indeterminate, and circular progress indicators.
package progress

import (
	"image"
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/tokens"
)

// Progress keeps the reported value accurate while smoothly animating its fill.
type Progress struct {
	widget.ProgressBar
	displayed  float64
	animation  *fyne.Animation
	generation uint64
}

// New creates a compact determinate progress bar.
func New() *Progress {
	p := &Progress{}
	p.ExtendBaseWidget(p)
	p.Max = 1
	p.TextFormatter = func() string { return "" }
	return p
}

func (p *Progress) SetValue(value float64) {
	if math.IsNaN(value) {
		return
	}
	value = max(0, min(1, value))
	p.StopAnimation()
	start := p.displayed
	p.ProgressBar.SetValue(value)
	if value == 0 || start == value {
		p.displayed = value
		p.Refresh()
		return
	}
	gen := p.generation
	p.animation = fyne.NewAnimation(160*time.Millisecond, func(fraction float32) {
		fyne.Do(func() {
			if gen != p.generation {
				return
			}
			p.displayed = start + (value-start)*float64(fraction)
			p.Refresh()
		})
	})
	p.animation.Curve = fyne.AnimationEaseOut
	p.animation.Start()
}

// StopAnimation invalidates frames already queued by an older transition.
func (p *Progress) StopAnimation() {
	p.generation++
	if p.animation != nil {
		p.animation.Stop()
		p.animation = nil
	}
}

func (*Progress) MinSize() fyne.Size { return fyne.NewSize(100, 10) }

func (p *Progress) CreateRenderer() fyne.WidgetRenderer {
	r := &thinProgressRenderer{
		progress: p,
		track:    canvas.NewRectangle(nil),
		bar:      canvas.NewRectangle(nil),
	}
	r.Refresh()
	return r
}

type thinProgressRenderer struct {
	progress   *Progress
	track, bar *canvas.Rectangle
}

func (r *thinProgressRenderer) Layout(size fyne.Size) {
	r.track.Resize(size)
	radius := min(tokens.PillRadius(size), tokens.RadiusSmall())
	if tokens.RadiusSurface() >= tokens.RadiusSurfaceBase {
		radius = tokens.PillRadius(size)
	}
	r.track.CornerRadius, r.bar.CornerRadius = radius, radius
	ratio := max(0, min(1, r.progress.displayed))
	r.bar.Resize(fyne.NewSize(size.Width*float32(ratio), size.Height))
}

func (*thinProgressRenderer) MinSize() fyne.Size { return fyne.NewSize(100, 10) }

func (r *thinProgressRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.track, r.bar}
}

func (r *thinProgressRenderer) Destroy() { r.progress.StopAnimation() }

func (r *thinProgressRenderer) Refresh() {
	r.track.FillColor = ftheme.Color(ftheme.ColorNameInputBorder)
	r.bar.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
	r.Layout(r.progress.Size())
	r.track.Refresh()
	r.bar.Refresh()
}

// Activity is an indeterminate progress bar with compact height.
type Activity struct{ widget.ProgressBarInfinite }

// NewActivity creates an indeterminate progress indicator.
func NewActivity() *Activity {
	a := &Activity{}
	a.ExtendBaseWidget(a)
	return a
}

func (*Activity) MinSize() fyne.Size { return fyne.NewSize(100, 10) }

// Ring presents a circular percentage indicator.
type Ring struct {
	widget.BaseWidget
	value float64
	text  string
}

// NewRing creates a circular progress indicator.
func NewRing() *Ring {
	ring := &Ring{text: "…"}
	ring.ExtendBaseWidget(ring)
	return ring
}

func (ring *Ring) SetValue(value float64, text string) {
	ring.value = max(0, min(1, value))
	ring.text = text
	ring.Refresh()
}

func (ring *Ring) CreateRenderer() fyne.WidgetRenderer {
	raster := canvas.NewRaster(func(width, height int) image.Image {
		img := image.NewRGBA(image.Rect(0, 0, width, height))
		foreground := ftheme.Color(ftheme.ColorNamePrimary)
		track := ftheme.Color(ftheme.ColorNameInputBorder)
		cx, cy := float64(width)/2, float64(height)/2
		radius := float64(min(width, height))/2 - 6
		thickness := float64(min(width, height)) * 0.085
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
				dist := math.Hypot(dx, dy)
				cov := max(0, min(1, thickness/2+0.5-math.Abs(dist-radius)))
				if cov == 0 {
					continue
				}
				angle := math.Mod(math.Atan2(dy, dx)+math.Pi/2+2*math.Pi, 2*math.Pi)
				c := track
				if angle < ring.value*2*math.Pi {
					c = foreground
				}
				r, g, b, a := c.RGBA()
				img.SetRGBA(x, y, color.RGBA{
					R: uint8(float64(r>>8) * cov),
					G: uint8(float64(g>>8) * cov),
					B: uint8(float64(b>>8) * cov),
					A: uint8(float64(a>>8) * cov),
				})
			}
		}
		return img
	})
	label := canvas.NewText(ring.text, ftheme.Color(ftheme.ColorNameForeground))
	label.TextSize = 22
	label.TextStyle.Bold = true
	label.Alignment = fyne.TextAlignCenter
	return &ringRenderer{ring: ring, raster: raster, label: label}
}

type ringRenderer struct {
	ring   *Ring
	raster *canvas.Raster
	label  *canvas.Text
}

func (*ringRenderer) MinSize() fyne.Size { return fyne.NewSize(112, 112) }

func (r *ringRenderer) Layout(size fyne.Size) {
	r.raster.Resize(size)
	h := r.label.MinSize().Height
	r.label.Move(fyne.NewPos(0, (size.Height-h)/2))
	r.label.Resize(fyne.NewSize(size.Width, h))
}

func (r *ringRenderer) Refresh() {
	r.label.Text = r.ring.text
	r.label.Color = ftheme.Color(ftheme.ColorNameForeground)
	r.label.Refresh()
	r.raster.Refresh()
	r.Layout(r.ring.Size())
}

func (r *ringRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.raster, r.label}
}

func (*ringRenderer) Destroy() {}
