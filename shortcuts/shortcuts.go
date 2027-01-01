// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package shortcuts formats platform keyboard shortcuts and provides a
// keyboard shortcut reference modal.
package shortcuts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/modal"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/tabs"
)

// Label formats a keyboard shortcut with platform modifier conventions.
func Label(shortcut fyne.Shortcut) string {
	key, ok := shortcut.(fyne.KeyboardShortcut)
	if !ok {
		return ""
	}
	return formatShortcut(key.Mod(), keyLabel(key.Key()))
}

func keyLabel(key fyne.KeyName) string {
	switch key {
	case fyne.KeyLeft:
		return "←"
	case fyne.KeyRight:
		return "→"
	case fyne.KeyUp:
		return "↑"
	case fyne.KeyDown:
		return "↓"
	}
	return string(key)
}

// Binding describes a single shortcut entry for documentation modals.
type Binding struct {
	Shortcut string
	Label    string
}

// Group groups related shortcut bindings into a tab.
type Group struct {
	Title    string
	Bindings []Binding
}

// NewReferenceModal creates a tabbed modal displaying shortcut groups.
func NewReferenceModal(groups []Group, parent fyne.Window) *widget.PopUp {
	var popup *widget.PopUp
	dismiss := func() { popup.Hide() }
	items := make([]*tabs.Item, 0, len(groups))
	for _, g := range groups {
		rows := container.NewVBox()
		for _, b := range g.Bindings {
			keyLbl := widget.NewLabelWithStyle(b.Shortcut, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true, Bold: true})
			descLbl := widget.NewLabel(b.Label)
			rows.Add(container.NewBorder(nil, nil, nil, keyLbl, descLbl))
		}
		items = append(items, tabs.NewItem(g.Title, container.NewVScroll(rows)))
	}
	tabStrip := tabs.New(items...)
	closeBtn := button.New(uistrings.L("Close"), dismiss)
	closeBtn.Importance = widget.HighImportance
	popup = modal.NewWindow(
		uistrings.L("Keyboard Shortcuts"),
		ftheme.NewColoredResource(ftheme.HelpIcon(), ftheme.ColorNameForeground),
		tabStrip,
		modal.Actions(nil, closeBtn),
		dismiss,
		parent,
	)
	return popup
}
