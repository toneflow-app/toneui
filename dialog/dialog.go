// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package dialog provides confirmation, information, and entry dialogs built
// on the shared modal frame.
package dialog

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/modal"
	"github.com/toneflow-app/toneui/separator"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// Confirmation starts keyboard focus on Cancel when shown.
type Confirmation struct {
	*widget.PopUp
	cancel *button.Button
}

func (d *Confirmation) Show() {
	d.PopUp.Show()
	d.Canvas.Focus(d.cancel)
}

// NewConfirm presents a destructive confirmation dialog.
func NewConfirm(title, message, confirm string, callback func(bool), parent fyne.Window) *widget.PopUp {
	return NewConfirmation(title, message, confirm, nil, callback, parent).PopUp
}

// NewConfirmation builds a destructive confirmation dialog with explicit initial focus.
func NewConfirmation(title, message, confirm string, messageArgs []any, callback func(bool), parent fyne.Window) *Confirmation {
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	heading.Wrapping = fyne.TextWrapWord
	titleObj := container.NewThemeOverride(heading, theme.TypeTheme{SizeValue: tokens.TextSizeHeading})
	body := widget.NewLabel(message)
	if len(messageArgs) > 0 {
		body.SetText(fmt.Sprintf(message, messageArgs...))
	}
	body.Alignment = fyne.TextAlignCenter
	body.Wrapping = fyne.TextWrapWord
	hint := widget.NewLabel(uistrings.L("This action cannot be undone."))
	hint.Alignment = fyne.TextAlignCenter
	hint.Wrapping = fyne.TextWrapWord
	hint.Importance = widget.LowImportance
	hintObj := container.NewThemeOverride(hint, theme.TypeTheme{SizeValue: tokens.TextSizeCaption})
	notice := &warningBadge{}
	notice.ExtendBaseWidget(notice)
	desc := container.NewVBox(
		container.NewCenter(notice),
		container.New(layout.NewCustomPaddedLayout(12, 4, 0, 0), titleObj),
		body,
		hintObj,
	)
	page := container.New(layout.NewCustomPaddedLayout(24, 24, 24, 24), desc)

	var prompt *widget.PopUp
	responded := false
	respond := func(confirmed bool) {
		if responded {
			return
		}
		responded = true
		prompt.Hide()
		if callback != nil {
			callback(confirmed)
		}
	}
	cancel := button.NewWithIcon(uistrings.L("Cancel"), ftheme.CancelIcon(), func() { respond(false) })
	accept := button.NewWithIcon(confirm, ftheme.DeleteIcon(), func() { respond(true) })
	accept.Importance = widget.HighImportance
	onKey := func(e *fyne.KeyEvent) bool {
		if e.Name != fyne.KeyEscape {
			return false
		}
		respond(false)
		return true
	}
	cancel.OnKey = onKey
	accept.OnKey = onKey
	actions := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(max(128, cancel.MinSize().Width), 40), cancel),
		container.NewGridWrap(fyne.NewSize(max(128, accept.MinSize().Width), 40), accept),
	)
	footer := container.New(layout.NewCustomPaddedLayout(16, 16, 24, 24), container.NewBorder(nil, nil, nil, actions))
	content := container.NewBorder(nil, container.NewVBox(separator.New(), footer), nil, nil, page)
	prompt = modal.New(modal.NewFrame(content), parent)
	size := parent.Canvas().Size()
	prompt.Resize(fyne.NewSize(min(float32(560), max(0, size.Width-32)), prompt.MinSize().Height))
	return &Confirmation{PopUp: prompt, cancel: cancel}
}

type warningBadge struct{ widget.BaseWidget }

func (w *warningBadge) CreateRenderer() fyne.WidgetRenderer {
	r := &warningBadgeRenderer{
		notice:     w,
		background: canvas.NewCircle(color.Transparent),
		icon:       widget.NewIcon(ftheme.WarningIcon()),
	}
	r.Refresh()
	return r
}

type warningBadgeRenderer struct {
	notice     *warningBadge
	background *canvas.Circle
	icon       *widget.Icon
}

func (*warningBadgeRenderer) MinSize() fyne.Size { return fyne.NewSize(56, 56) }

func (r *warningBadgeRenderer) Layout(size fyne.Size) {
	d := min(size.Width, size.Height)
	r.background.Move(fyne.NewPos((size.Width-d)/2, (size.Height-d)/2))
	r.background.Resize(fyne.NewSize(d, d))
	r.icon.Move(fyne.NewPos((size.Width-28)/2, (size.Height-28)/2))
	r.icon.Resize(fyne.NewSize(28, 28))
}

func (r *warningBadgeRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.icon}
}

func (*warningBadgeRenderer) Destroy() {}

func (r *warningBadgeRenderer) Refresh() {
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	tint := color.NRGBAModel.Convert(r.notice.Theme().Color(ftheme.ColorNameWarning, variant)).(color.NRGBA)
	tint.A = 28
	r.background.FillColor = tint
	r.icon.SetResource(ftheme.NewColoredResource(ftheme.WarningIcon(), ftheme.ColorNameWarning))
	r.Layout(r.notice.Size())
	r.background.Refresh()
	r.icon.Refresh()
}

// ShowInformation displays an informational modal dialog.
func ShowInformation(title, message string, parent fyne.Window) {
	var popup *widget.PopUp
	dismiss := func() { popup.Hide() }
	body := widget.NewLabel(message)
	body.Wrapping = fyne.TextWrapWord
	closeBtn := button.New(uistrings.L("Close"), dismiss)
	closeBtn.Importance = widget.HighImportance
	popup = modal.NewWindow(title, ftheme.InfoIcon(), body, modal.Actions(nil, closeBtn), dismiss, parent)
	popup.Show()
}

// NewEntryForm displays a validated text input modal dialog.
func NewEntryForm(title, label, confirm string, entry *input.Entry, callback func(bool), parent fyne.Window) *widget.PopUp {
	var popup *widget.PopUp
	responded := false
	respond := func(accepted bool) {
		if responded {
			return
		}
		responded = true
		popup.Hide()
		callback(accepted)
	}
	cancel := button.New(uistrings.L("Cancel"), func() { respond(false) })
	accept := button.New(confirm, func() {
		if entry.Validate() == nil {
			respond(true)
		}
	})
	accept.Importance = widget.HighImportance
	update := func() {
		if entry.Validate() == nil {
			accept.Enable()
		} else {
			accept.Disable()
		}
	}
	prev := entry.OnChanged
	entry.OnChanged = func(v string) {
		if prev != nil {
			prev(v)
		}
		update()
	}
	body := container.NewVBox(widget.NewLabel(label), entry)
	popup = modal.NewWindow(title, ftheme.DocumentSaveIcon(), body, modal.Actions(nil, cancel, accept), func() { respond(false) }, parent)
	update()
	return popup
}
