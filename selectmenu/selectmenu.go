// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package selectmenu provides a dropdown select widget supporting custom labels,
// icons, and disabled options.
package selectmenu

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	uistrings "github.com/toneflow-app/toneui/strings"
)

// MenuPresenter displays a menu anchored below anchor and returns a hide function.
type MenuPresenter func(menu *fyne.Menu, c fyne.Canvas, anchor fyne.CanvasObject, width float32) func()

var (
	presenterMu sync.RWMutex
	presenter   MenuPresenter
)

// SetMenuPresenter overrides the dropdown menu popup used by Select.
// When nil, Fyne's widget.PopUpMenu is used.
func SetMenuPresenter(fn MenuPresenter) {
	presenterMu.Lock()
	defer presenterMu.Unlock()
	presenter = fn
}

// Select retains native dropdown behavior with custom option labels, icons,
// and disabled items.
type Select struct {
	widget.Select

	hidePopup      func()
	OptionIcon     func(string) fyne.Resource
	OptionLabel    func(string) string
	OptionDisabled func(string) bool
}

// New creates a Select widget.
func New(options []string, changed func(string)) *Select {
	s := &Select{}
	s.Options, s.OnChanged = options, changed
	s.PlaceHolder = uistrings.L("(Select one)")
	s.ExtendBaseWidget(s)
	s.Refresh()
	return s
}

func (s *Select) Cursor() desktop.Cursor {
	if s.Disabled() {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

func (s *Select) Tapped(*fyne.PointEvent) {
	if s.Disabled() {
		return
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(s)
	if c == nil {
		return
	}
	s.HideMenu()
	c.Focus(s)
	items := make([]*fyne.MenuItem, len(s.Options))
	for i, option := range s.Options {
		item := fyne.NewMenuItem(s.optionLabel(option), func() {
			s.SetSelected(option)
			c.Focus(s)
		})
		if s.OptionIcon != nil {
			item.Icon = s.OptionIcon(option)
		}
		item.Checked = option == s.Selected
		item.Disabled = s.OptionDisabled != nil && s.OptionDisabled(option)
		items[i] = item
	}
	menu := fyne.NewMenu("", items...)
	presenterMu.RLock()
	fn := presenter
	presenterMu.RUnlock()
	if fn != nil {
		s.hidePopup = fn(menu, c, s, s.Size().Width)
		return
	}
	popup := widget.NewPopUpMenu(menu, c)
	popup.Resize(fyne.NewSize(s.Size().Width, popup.MinSize().Height))
	popup.ShowAtRelativePosition(fyne.NewPos(0, s.Size().Height+4), s)
	s.hidePopup = popup.Hide
}

func (s *Select) TypedKey(event *fyne.KeyEvent) {
	switch event.Name {
	case fyne.KeySpace, fyne.KeyUp, fyne.KeyDown:
		s.Tapped(nil)
	default:
		s.Select.TypedKey(event)
	}
}

func (s *Select) HideMenu() {
	if s.hidePopup != nil {
		s.hidePopup()
		s.hidePopup = nil
	}
}

func (s *Select) Hide() {
	s.HideMenu()
	s.Select.Hide()
}

func (s *Select) Disable() {
	s.HideMenu()
	s.Select.Disable()
}

func (s *Select) optionLabel(value string) string {
	if s.OptionLabel != nil {
		return s.OptionLabel(value)
	}
	return value
}

func (s *Select) CreateRenderer() fyne.WidgetRenderer {
	r := &selectLabelRenderer{
		WidgetRenderer: s.Select.CreateRenderer(),
		control:        s,
		selectedIcon:   &canvas.Image{FillMode: canvas.ImageFillContain},
	}
	r.Refresh()
	return r
}

type selectLabelRenderer struct {
	fyne.WidgetRenderer
	control      *Select
	selectedIcon *canvas.Image
}

func (r *selectLabelRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	for _, obj := range r.Objects() {
		if lbl, ok := obj.(*widget.RichText); ok {
			for _, seg := range lbl.Segments {
				if text, ok := seg.(*widget.TextSegment); ok {
					text.Text = r.control.optionLabel(r.control.Selected)
				}
			}
			lbl.Refresh()
		}
	}
	if r.control.OptionIcon != nil && r.control.Selected != "" {
		r.selectedIcon.Resource = r.control.OptionIcon(r.control.Selected)
		r.selectedIcon.Show()
		r.selectedIcon.Refresh()
	} else {
		r.selectedIcon.Hide()
	}
	r.Layout(r.control.Size())
}

func (r *selectLabelRenderer) Objects() []fyne.CanvasObject {
	return append(r.WidgetRenderer.Objects(), r.selectedIcon)
}

func (r *selectLabelRenderer) MinSize() fyne.Size {
	size := r.WidgetRenderer.MinSize()
	if r.control.OptionIcon != nil && r.control.Selected != "" {
		size.Width += r.iconOffset()
	}
	return size
}

func (r *selectLabelRenderer) iconOffset() float32 {
	return ftheme.Size(ftheme.SizeNameInlineIcon) + ftheme.Padding()*2
}

func (r *selectLabelRenderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	if !r.selectedIcon.Visible() {
		return
	}
	iconSize := ftheme.Size(ftheme.SizeNameInlineIcon)
	r.selectedIcon.Resize(fyne.NewSquareSize(iconSize))
	r.selectedIcon.Move(fyne.NewPos(ftheme.Padding()*2, (size.Height-iconSize)/2))
	for _, obj := range r.WidgetRenderer.Objects() {
		if lbl, ok := obj.(*widget.RichText); ok {
			lbl.Move(lbl.Position().Add(fyne.NewPos(r.iconOffset(), 0)))
			lbl.Resize(fyne.NewSize(max(float32(0), lbl.Size().Width-r.iconOffset()), lbl.Size().Height))
		}
	}
}
