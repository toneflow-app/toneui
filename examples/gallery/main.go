// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/empty"
	"github.com/toneflow-app/toneui/folderpicker"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/jogslider"
	"github.com/toneflow-app/toneui/menu"
	"github.com/toneflow-app/toneui/parameter"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/selectmenu"
	"github.com/toneflow-app/toneui/separator"
	"github.com/toneflow-app/toneui/slider"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/tabs"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/themecard"
	"github.com/toneflow-app/toneui/tile"
	"github.com/toneflow-app/toneui/toggle"
)

func main() {
	a := app.New()
	light := false
	paletteID := theme.DefaultColorTheme
	apply := func() {
		a.Settings().SetTheme(theme.Theme{Light: light, Inter: true, Palette: paletteID})
	}
	apply()
	menu.UseForSelectMenu()

	w := a.NewWindow("toneui Gallery")
	w.Resize(fyne.NewSize(960, 680))

	primary := button.New("Primary Action", func() {})
	primary.Importance = widget.HighImportance
	secondary := button.New("Secondary", func() {})
	help := button.NewHelp(func() {})
	closeBtn := button.NewClose(func() {})

	sl := slider.New(0, 100)
	sl.SetValue(62)
	jog := jogslider.New()
	seg := segmented.New([]string{"Overview", "Controls", "Themes"}, nil)
	sel := selectmenu.New([]string{"Option Alpha", "Option Beta", "Option Gamma"}, nil)
	sel.SetSelected("Option Alpha")

	prog := progress.New()
	prog.SetValue(0.68)
	ring := progress.NewRing()
	ring.SetValue(0.72, "72%")

	sw := toggle.NewThemeSwitch(func(checked bool) {
		light = checked
		apply()
	})
	chk := toggle.NewCheck("Enable smooth transitions")
	chk.SetChecked(true)

	stepper := input.NewNumberStepper(440, 10, 20, 20000, "Hz", nil)
	param := parameter.New("Frequency", 20, 2000, 1, 440,
		func(v float64) string { return fmt.Sprintf("%.0f Hz", v) },
		func(s string) (float64, bool) {
			v, err := strconv.ParseFloat(s, 64)
			return v, err == nil
		},
		func(float64) {},
	)

	card := tile.NewChoiceCard(ftheme.MediaPlayIcon(), "Balanced Mode", "Crisp outlines and subtle surface contrast", func() {})
	card.SetSelected(true)
	compact := tile.New(ftheme.DocumentIcon(), "FLAC", "Lossless", nil, func() {})
	compact.SetSelected(true)

	badges := container.NewHBox(
		badge.New("Neutral", badge.Neutral),
		badge.New("Primary", badge.Primary),
		badge.New("Success", badge.Success),
		badge.New("Warning", badge.Warning),
		badge.New("Error", badge.Error),
		badge.NewCount(12),
	)
	picked := widget.NewLabel("No folder selected yet.")
	picked.Importance = widget.LowImportance
	openPicker := button.NewWithIcon("Open Folder Picker", ftheme.FolderOpenIcon(), func() {
		folderpicker.New(w, "", func(uri fyne.ListableURI, err error) {
			if err == nil && uri != nil {
				picked.SetText(uri.Path())
			}
		}).Show()
	})
	emptyDemo := empty.New(ftheme.FolderOpenIcon(), "No items yet", "Add a folder to browse files and preview empty states.", openPicker)

	controlsPage := container.NewVScroll(container.NewVBox(
		surface.WorkspacePanel(widget.NewLabelWithStyle("Buttons & Actions", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewHBox(primary, secondary, help, closeBtn)),
		surface.WorkspacePanel(widget.NewLabelWithStyle("Badges & Counters", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			badges),
		surface.WorkspacePanel(widget.NewLabelWithStyle("Selection & Toggles", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewVBox(seg, sel, container.NewHBox(sw, chk))),
		surface.WorkspacePanel(widget.NewLabelWithStyle("Sliders & Inputs", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewVBox(sl, jog, param.Row, stepper.Content())),
		surface.WorkspacePanel(widget.NewLabelWithStyle("Progress & Cards", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewVBox(prog, container.NewHBox(ring, card, compact))),
		surface.WorkspacePanel(widget.NewLabelWithStyle("Empty State & Folder Picker", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewVBox(emptyDemo, container.NewCenter(picked))),
	))

	themeGrid := container.NewGridWrap(fyne.NewSize(210, 175))
	var cards []*themecard.Card
	for _, ct := range theme.ColorThemes() {
		ct := ct
		c := themecard.New(ct, func() {
			paletteID = ct.ID
			apply()
			for _, other := range cards {
				other.SetSelected(other.Theme.ID == ct.ID)
			}
		})
		c.SetSelected(ct.ID == paletteID)
		cards = append(cards, c)
		themeGrid.Add(c)
	}
	themesPage := container.NewVScroll(container.NewPadded(themeGrid))

	tabStrip := tabs.New(
		tabs.NewItem("Components", controlsPage),
		tabs.NewItem("Built-in Themes (9)", themesPage),
	)

	w.SetContent(container.NewBorder(
		container.NewVBox(container.NewPadded(widget.NewLabelWithStyle("toneui — Component Gallery", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})), separator.New()),
		nil, nil, nil,
		container.NewPadded(tabStrip),
	))
	w.ShowAndRun()
}
