// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Command screenshots renders each toneui component separately in both light
// and dark modes using Fyne's headless test driver and saves PNG files under
// docs/screenshots/.
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/empty"
	"github.com/toneflow-app/toneui/folderpicker"
	"github.com/toneflow-app/toneui/header"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/jogslider"
	"github.com/toneflow-app/toneui/modal"
	"github.com/toneflow-app/toneui/parameter"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/selectmenu"
	"github.com/toneflow-app/toneui/separator"
	"github.com/toneflow-app/toneui/slider"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/tabs"
	"github.com/toneflow-app/toneui/terminal"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/themecard"
	"github.com/toneflow-app/toneui/tile"
	"github.com/toneflow-app/toneui/toggle"
	"github.com/toneflow-app/toneui/window"
)

type shot struct {
	name  string
	size  fyne.Size
	build func(c fyne.Canvas) fyne.CanvasObject
}

func main() {
	outDir := filepath.Join("docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	shots := []shot{
		{
			name: "button",
			size: fyne.NewSize(460, 76),
			build: func(c fyne.Canvas) fyne.CanvasObject {
				primary := button.New("Primary", nil)
				primary.Importance = widget.HighImportance
				secondary := button.New("Secondary", nil)
				choice := button.NewChoiceButton(c, ftheme.MediaPlayIcon(), "Visual", nil)
				choice.SetActive(true)
				help := button.NewHelp(nil)
				closeBtn := button.NewClose(nil)
				macClose := button.NewMacClose(nil)
				return container.NewCenter(container.NewHBox(primary, secondary, choice, help, closeBtn, container.NewCenter(macClose)))
			},
		},
		{
			name: "slider",
			size: fyne.NewSize(420, 68),
			build: func(fyne.Canvas) fyne.CanvasObject {
				s := slider.New(0, 100)
				s.SetValue(62)
				return container.NewVBox(layout.NewSpacer(), s, layout.NewSpacer())
			},
		},
		{
			name: "jogslider",
			size: fyne.NewSize(420, 68),
			build: func(fyne.Canvas) fyne.CanvasObject {
				j := jogslider.New()
				return container.NewVBox(layout.NewSpacer(), j, layout.NewSpacer())
			},
		},
		{
			name: "parameter",
			size: fyne.NewSize(440, 136),
			build: func(fyne.Canvas) fyne.CanvasObject {
				parse := func(s string) (float64, bool) {
					v, err := strconv.ParseFloat(s, 64)
					return v, err == nil
				}
				p := parameter.New("Frequency", 20, 2000, 1, 440,
					func(v float64) string { return fmt.Sprintf("%.0f Hz", v) }, parse, func(float64) {})
				j := parameter.NewJog(parameter.LabelWidth, "Value", 0, 10, 0.5, 4.5,
					func(v float64) string { return fmt.Sprintf("%.1f", v) }, parse, func(float64) {})
				return container.NewVBox(p.Row, j.Row)
			},
		},
		{
			name: "segmented",
			size: fyne.NewSize(420, 76),
			build: func(fyne.Canvas) fyne.CanvasObject {
				return container.NewCenter(segmented.New([]string{"Overview", "Controls", "Themes"}, nil))
			},
		},
		{
			name: "selectmenu",
			size: fyne.NewSize(340, 76),
			build: func(fyne.Canvas) fyne.CanvasObject {
				s := selectmenu.New([]string{"Default", "Catppuccin", "Tokyo Night"}, nil)
				s.SetSelected("Catppuccin")
				return container.NewVBox(layout.NewSpacer(), s, layout.NewSpacer())
			},
		},
		{
			name: "toggle",
			size: fyne.NewSize(440, 118),
			build: func(fyne.Canvas) fyne.CanvasObject {
				sw := toggle.NewThemeSwitch(nil)
				sw.SetChecked(true)
				chk := toggle.NewCheck("Enable smooth transitions")
				chk.SetChecked(true)
				fade := toggle.NewTile("Fade In", ftheme.MediaPlayIcon())
				fade.SetChecked(true)
				return container.NewVBox(container.NewHBox(sw, layout.NewSpacer(), chk), fade)
			},
		},
		{
			name: "input",
			size: fyne.NewSize(420, 128),
			build: func(fyne.Canvas) fyne.CanvasObject {
				e := input.NewEntry()
				e.SetText("Tone Flow")
				st := input.NewNumberStepper(440, 10, 20, 20000, "Hz", nil)
				return container.NewVBox(input.EntryContent(e), st.Content())
			},
		},
		{
			name: "progress",
			size: fyne.NewSize(440, 168),
			build: func(fyne.Canvas) fyne.CanvasObject {
				p := progress.New()
				p.SetValue(0.68)
				ring := progress.NewRing()
				ring.SetValue(0.72, "72%")
				return container.NewBorder(nil, nil, container.NewCenter(ring), nil,
					container.NewVBox(layout.NewSpacer(), p, layout.NewSpacer()))
			},
		},
		{
			name: "tile",
			size: fyne.NewSize(520, 128),
			build: func(fyne.Canvas) fyne.CanvasObject {
				c1 := tile.NewChoiceCard(ftheme.MediaPlayIcon(), "Balanced Mode", "Crisp outlines and contrast", nil)
				c1.SetSelected(true)
				t1 := tile.New(ftheme.DocumentIcon(), "FLAC", "Lossless", nil, nil)
				t1.SetSelected(true)
				t2 := tile.New(ftheme.MediaMusicIcon(), "MP3", "Lossy", nil, nil)
				return container.NewCenter(container.NewHBox(c1, t1, t2))
			},
		},
		{
			name: "tabs",
			size: fyne.NewSize(460, 148),
			build: func(fyne.Canvas) fyne.CanvasObject {
				return tabs.New(
					tabs.NewItem("General", container.NewPadded(widget.NewLabel("General settings content"))),
					tabs.NewItem("Appearance", container.NewPadded(widget.NewLabel("Appearance settings content"))),
					tabs.NewItem("Shortcuts", container.NewPadded(widget.NewLabel("Shortcuts content"))),
				)
			},
		},
		{
			name: "surface",
			size: fyne.NewSize(460, 176),
			build: func(fyne.Canvas) fyne.CanvasObject {
				nav1 := surface.NewNavigationRow(ftheme.HomeIcon(), "01", "Overview", nil)
				nav1.SetSelected(true)
				nav2 := surface.NewNavigationRow(ftheme.SettingsIcon(), "02", "Appearance", nil)
				return surface.WorkspacePanel(
					widget.NewLabelWithStyle("Workspace Panel", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					container.NewVBox(nav1, nav2),
				)
			},
		},
		{
			name: "header",
			size: fyne.NewSize(480, 90),
			build: func(fyne.Canvas) fyne.CanvasObject {
				h := header.NewActionHeader(
					widget.NewLabelWithStyle("Panel Title", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					button.New("Export", nil),
					button.NewHelp(nil),
				)
				return container.NewVBox(h, separator.New(), widget.NewLabel("Body content sits cleanly beneath the header."))
			},
		},
		{
			name: "terminal",
			size: fyne.NewSize(460, 118),
			build: func(fyne.Canvas) fyne.CanvasObject {
				lbl := widget.NewLabelWithStyle("$ go test ./...\nok  github.com/toneflow-app/toneui/theme\nok  github.com/toneflow-app/toneui/button",
					fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
				return terminal.New(lbl)
			},
		},
		{
			name: "modal",
			size: fyne.NewSize(520, 270),
			build: func(fyne.Canvas) fyne.CanvasObject {
				cancel := button.New("Cancel", nil)
				save := button.New("Save", nil)
				save.Importance = widget.HighImportance
				body := widget.NewLabel("Framed modal content with shared header and footer actions.")
				body.Wrapping = fyne.TextWrapWord
				content := modal.NewContent(body, modal.Actions(nil, cancel, save), modal.Options{
					FooterSeparator: true,
					Subtitle:        "Subtitle",
				})
				return modal.NewFrame(content)
			},
		},
		{
			name: "window",
			size: fyne.NewSize(480, 74),
			build: func(fyne.Canvas) fyne.CanvasObject {
				bar := window.NewTitleBar(container.NewHBox(
					widget.NewLabelWithStyle("File", fyne.TextAlignLeading, fyne.TextStyle{}),
					widget.NewLabelWithStyle("Edit", fyne.TextAlignLeading, fyne.TextStyle{}),
					widget.NewLabelWithStyle("View", fyne.TextAlignLeading, fyne.TextStyle{}),
				))
				bar.ShowControls(window.Actions{})
				return container.NewVBox(layout.NewSpacer(), bar, layout.NewSpacer())
			},
		},
		{
			name: "badge",
			size: fyne.NewSize(460, 72),
			build: func(fyne.Canvas) fyne.CanvasObject {
				return container.NewCenter(container.NewHBox(
					badge.New("Neutral", badge.Neutral),
					badge.New("Primary", badge.Primary),
					badge.New("Success", badge.Success),
					badge.New("Warning", badge.Warning),
					badge.New("Error", badge.Error),
					badge.NewCount(12),
				))
			},
		},
		{
			name: "empty",
			size: fyne.NewSize(460, 230),
			build: func(fyne.Canvas) fyne.CanvasObject {
				action := button.NewWithIcon("Add Folder", ftheme.FolderNewIcon(), nil)
				action.Importance = widget.HighImportance
				return empty.New(ftheme.FolderOpenIcon(), "No items yet", "Add a folder to start browsing your local files.", action)
			},
		},
		{
			name: "folderpicker",
			size: fyne.NewSize(880, 560),
			build: func(fyne.Canvas) fyne.CanvasObject {
				return widget.NewLabel("")
			},
		},
		{
			name: "themes",
			size: fyne.NewSize(690, 560),
			build: func(fyne.Canvas) fyne.CanvasObject {
				grid := container.NewGridWithColumns(3)
				for _, ct := range theme.ColorThemes() {
					c := themecard.New(ct, nil)
					if ct.ID == theme.DefaultColorTheme {
						c.SetSelected(true)
					}
					grid.Add(c)
				}
				return grid
			},
		},
	}

	app := test.NewApp()
	defer app.Quit()

	for _, mode := range []struct {
		label string
		light bool
	}{
		{"light", true},
		{"dark", false},
	} {
		app.Settings().SetTheme(theme.Theme{
			Light:   mode.light,
			Inter:   true,
			Palette: theme.DefaultColorTheme,
		})
		for _, s := range shots {
			w := app.NewWindow(s.name)
			w.Resize(s.size)
			var dismiss func()
			if s.name == "folderpicker" {
				bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameBackground))
				w.SetContent(bg)
				w.Resize(s.size)
				p := folderpicker.NewFilePicker(w, "docs/screenshots", folderpicker.ImageFiles(), nil)
				p.Show()
				p.Resize(fyne.NewSize(s.size.Width-32, s.size.Height-32))
				time.Sleep(200 * time.Millisecond)
				dismiss = p.Dismiss
			} else {
				bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameBackground))
				content := container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(16, 16, 16, 16), s.build(w.Canvas())))
				w.SetContent(content)
				w.Resize(s.size)
			}
			img := w.Canvas().Capture()
			if dismiss != nil {
				dismiss()
			}
			outPath := filepath.Join(outDir, fmt.Sprintf("%s-%s.png", s.name, mode.label))
			f, err := os.Create(outPath)
			if err != nil {
				panic(err)
			}
			if err := png.Encode(f, img); err != nil {
				_ = f.Close()
				panic(err)
			}
			_ = f.Close()
			w.Close()
			fmt.Println("wrote", outPath)
		}
	}
}
