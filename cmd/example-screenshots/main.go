// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Command example-screenshots captures light and dark screenshots of the
// toneui example apps into docs/screenshots/.
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/test"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/header"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/split"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/terminal"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tile"
	"github.com/toneflow-app/toneui/toggle"
)

type shot struct {
	name  string
	size  fyne.Size
	build func(light bool) fyne.CanvasObject
}

func main() {
	outDir := filepath.Join("docs", "screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	shots := []shot{
		{
			name: "example-tasks",
			size: fyne.NewSize(740, 440),
			build: func(light bool) fyne.CanvasObject {
				sw := toggle.NewThemeSwitch(nil)
				sw.SetChecked(light)
				addBtn := button.NewWithIcon("New Task", ftheme.ContentAddIcon(), nil)
				addBtn.Importance = widget.HighImportance
				hdr := header.NewActionHeader(
					container.NewHBox(widget.NewLabelWithStyle("Tasks", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewCenter(badge.NewCount(3))),
					sw, addBtn,
				)
				seg := segmented.New([]string{"All", "Active", "Done"}, nil)
				prog := progress.New()
				prog.SetValue(0.25)
				statusBar := container.NewBorder(nil, nil, nil, widget.NewLabel("1 of 4 completed"), container.NewVBox(prog))

				rows := []struct {
					title, prio string
					v           badge.Variant
					done        bool
				}{
					{"Review pull request #42", "High", badge.Error, false},
					{"Update release notes for v0.3", "Medium", badge.Warning, false},
					{"Prepare demo screenshots", "Low", badge.Neutral, true},
					{"Refactor theme token docs", "Low", badge.Neutral, false},
				}
				list := container.NewVBox()
				for i, r := range rows {
					chk := toggle.NewCheck(r.title)
					chk.SetChecked(r.done)
					edit := button.NewWithIcon("", ftheme.DocumentCreateIcon(), nil)
					edit.Importance = widget.LowImportance
					edit.SetControlOutline(false)
					del := button.NewWithIcon("", ftheme.DeleteIcon(), nil)
					del.Importance = widget.LowImportance
					del.SetControlOutline(false)
					rs := surface.NewRow()
					rs.Apply(surface.RowState{Alternate: i%2 == 1})
					line := container.NewBorder(nil, nil, nil, container.NewHBox(container.NewCenter(badge.New(r.prio, r.v)), edit, del), chk)
					list.Add(container.NewStack(rs.Background, rs.Focus, container.NewPadded(line)))
				}
				return container.NewPadded(surface.WorkspacePanel(container.NewVBox(hdr, seg, statusBar), list))
			},
		},
		{
			name: "example-pomodoro",
			size: fyne.NewSize(460, 440),
			build: func(light bool) fyne.CanvasObject {
				sw := toggle.NewThemeSwitch(nil)
				sw.SetChecked(light)
				gear := button.NewWithIcon("", ftheme.SettingsIcon(), nil)
				gear.Importance = widget.LowImportance
				gear.SetControlOutline(false)
				top := container.NewBorder(nil, nil, container.NewCenter(badge.New("Running", badge.Primary)), container.NewHBox(sw, gear))
				seg := segmented.New([]string{"Focus", "Short Break", "Long Break"}, nil)
				ring := progress.NewRing()
				ring.SetValue(0.38, "15:30")
				reset := button.NewWithIcon("Reset", ftheme.ViewRefreshIcon(), nil)
				pause := button.NewWithIcon("Pause", ftheme.MediaPauseIcon(), nil)
				pause.Importance = widget.HighImportance
				ctrls := surface.CompactWorkspacePanel(container.NewHBox(layout.NewSpacer(), reset, pause, layout.NewSpacer()))
				body := container.NewVBox(
					top,
					container.New(layout.NewCustomPaddedLayout(12, 12, 0, 0), seg),
					container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(180), ring)),
					layout.NewSpacer(),
					ctrls,
				)
				return container.NewPadded(surface.WorkspaceSurface(body))
			},
		},
		{
			name: "example-notes",
			size: fyne.NewSize(820, 460),
			build: func(light bool) fyne.CanvasObject {
				search := input.NewEntry()
				search.SetPlaceHolder("Search notes…")
				newBtn := button.NewWithIcon("New", ftheme.ContentAddIcon(), nil)
				newBtn.Importance = widget.HighImportance
				sw := toggle.NewThemeSwitch(nil)
				sw.SetChecked(light)
				n1 := surface.NewNavigationRow(ftheme.DocumentIcon(), "", "Welcome", nil)
				n1.SetSelected(true)
				n2 := surface.NewNavigationRow(ftheme.DocumentIcon(), "", "Release Checklist", nil)
				n3 := surface.NewNavigationRow(ftheme.DocumentIcon(), "", "UI Ideas", nil)
				sideHdr := container.NewVBox(container.NewBorder(nil, nil, widget.NewLabelWithStyle("Notes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), newBtn), search)
				sidebar := surface.WorkspacePanel(sideHdr, container.NewBorder(nil, sw, nil, nil, container.NewVBox(n1, n2, n3)))

				title := input.NewEntry()
				title.SetText("Welcome")
				body := input.NewMultiLineEntry()
				body.Wrapping = fyne.TextWrapWord
				body.SetText("Write thoughts, drafts, or meeting notes here.\n\nUse the sidebar to switch notes, search, or export everything to a folder.")
				export := button.NewWithIcon("Export", ftheme.FolderOpenIcon(), nil)
				del := button.NewWithIcon("", ftheme.DeleteIcon(), nil)
				del.Importance = widget.LowImportance
				del.SetControlOutline(false)
				edHdr := container.NewBorder(nil, nil, nil, container.NewHBox(container.NewCenter(badge.New("21 words", badge.Neutral)), export, del), title)
				editor := surface.WorkspacePanel(edHdr, body)
				sp := container.NewHSplit(sidebar, editor)
				sp.Offset = 0.33
				return container.NewPadded(split.WithHiddenDivider(sp))
			},
		},
		{
			name: "example-converter",
			size: fyne.NewSize(860, 540),
			build: func(light bool) fyne.CanvasObject {
				sw := toggle.NewThemeSwitch(nil)
				sw.SetChecked(light)
				addBtn := button.NewWithIcon("Add Image", ftheme.ContentAddIcon(), nil)
				convBtn := button.NewWithIcon("Convert All", ftheme.MediaPlayIcon(), nil)
				convBtn.Importance = widget.HighImportance
				hdr := header.NewActionHeader(
					container.NewHBox(widget.NewLabelWithStyle("Batch Converter", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewCenter(badge.NewCount(2))),
					sw, addBtn, convBtn,
				)
				r1 := surface.NewRow()
				r1.Apply(surface.RowState{})
				l1 := container.NewStack(r1.Background, container.NewPadded(container.NewBorder(nil, nil, widget.NewIcon(ftheme.FileImageIcon()), container.NewCenter(badge.New("Done", badge.Success)), widget.NewLabel("hero-banner.png"))))
				r2 := surface.NewRow()
				r2.Apply(surface.RowState{Alternate: true})
				l2 := container.NewStack(r2.Background, container.NewPadded(container.NewBorder(nil, nil, widget.NewIcon(ftheme.FileImageIcon()), container.NewCenter(badge.New("Converting", badge.Primary)), widget.NewLabel("avatar-profile.jpg"))))
				left := surface.WorkspacePanel(widget.NewLabelWithStyle("Queue", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewVBox(l1, l2))

				t1 := tile.New(ftheme.FileImageIcon(), "WebP", "Smallest web", nil, nil)
				t1.SetSelected(true)
				t2 := tile.New(ftheme.FileImageIcon(), "PNG", "Lossless", nil, nil)
				t3 := tile.New(ftheme.FileImageIcon(), "AVIF", "Next-gen", nil, nil)
				qual := segmented.New([]string{"Compact", "Balanced", "Maximum"}, nil)
				qual.SetSelected(1)
				prog := progress.New()
				prog.SetValue(0.6)
				logLbl := widget.NewLabelWithStyle("Converting 2 file(s) to WebP (balanced)…", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
				logLbl.Wrapping = fyne.TextWrapWord
				right := surface.WorkspacePanel(widget.NewLabelWithStyle("Output Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
					container.NewVBox(
						widget.NewLabel("Format"),
						container.NewGridWithColumns(3, t1, t2, t3),
						widget.NewLabel("Quality"),
						qual,
						widget.NewLabel("Progress"),
						prog,
						widget.NewLabel("Log"),
						terminal.New(logLbl),
					))
				return container.NewPadded(container.NewBorder(container.NewPadded(hdr), nil, nil, nil, container.NewGridWithColumns(2, left, right)))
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
			bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameBackground))
			w.SetContent(container.NewStack(bg, s.build(mode.light)))
			w.Resize(s.size)
			img := w.Canvas().Capture()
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
