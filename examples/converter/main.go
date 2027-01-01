// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Example converter demonstrates a batch image converter queue built with toneui.
package main

import (
	"fmt"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/empty"
	"github.com/toneflow-app/toneui/folderpicker"
	"github.com/toneflow-app/toneui/header"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/terminal"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tile"
	"github.com/toneflow-app/toneui/toggle"
)

type queueItem struct {
	name   string
	status string
}

func main() {
	a := app.New()
	light := false
	applyTheme := func() {
		a.Settings().SetTheme(theme.Theme{Light: light, Inter: true, Palette: theme.DefaultColorTheme})
	}
	applyTheme()

	w := a.NewWindow("toneui — Image Converter")
	w.Resize(fyne.NewSize(880, 600))

	queue := []queueItem{
		{name: "hero-banner.png", status: "Queued"},
		{name: "avatar-profile.jpg", status: "Queued"},
	}
	format := "WebP"
	quality := 1 // 0=Compact, 1=Balanced, 2=Max
	converting := false

	queueBox := container.NewVBox()
	countBadge := badge.NewCount(len(queue))
	prog := progress.New()
	logText := widget.NewLabelWithStyle("Ready. Select format and click Convert All.", fyne.TextAlignLeading, fyne.TextStyle{Monospace: true})
	logText.Wrapping = fyne.TextWrapWord

	var renderQueue func()
	addImage := func() {
		folderpicker.NewFilePicker(w, "", folderpicker.ImageFiles(), func(uri fyne.URI, err error) {
			if err == nil && uri != nil {
				queue = append(queue, queueItem{name: filepath.Base(uri.Path()), status: "Queued"})
				renderQueue()
			}
		}).Show()
	}

	renderQueue = func() {
		countBadge.SetText(fmt.Sprintf("%d", len(queue)))
		var objs []fyne.CanvasObject
		for i, item := range queue {
			v := badge.Neutral
			switch item.status {
			case "Converting":
				v = badge.Primary
			case "Done":
				v = badge.Success
			}
			row := surface.NewRow()
			row.Apply(surface.RowState{Alternate: i%2 == 1})
			line := container.NewBorder(nil, nil, widget.NewIcon(ftheme.FileImageIcon()), container.NewCenter(badge.New(item.status, v)), widget.NewLabel(item.name))
			objs = append(objs, container.NewStack(row.Background, container.NewPadded(line)))
		}
		if len(objs) == 0 {
			add := button.NewWithIcon("Add Image", ftheme.ContentAddIcon(), addImage)
			add.Importance = widget.HighImportance
			objs = append(objs, empty.New(ftheme.FileImageIcon(), "Queue is empty", "Add PNG or JPEG images to convert them in batch.", add))
		}
		queueBox.Objects = objs
		queueBox.Refresh()
	}

	formats := []string{"WebP", "PNG", "AVIF"}
	captions := []string{"Smallest web", "Lossless", "Next-gen"}
	tiles := make([]*tile.Tile, len(formats))
	for i, f := range formats {
		fmtName := f
		idx := i
		t := tile.New(ftheme.FileImageIcon(), fmtName, captions[idx], nil, func() {
			format = fmtName
			for j, other := range tiles {
				other.SetSelected(j == idx)
			}
		})
		t.SetSelected(i == 0)
		tiles[i] = t
	}

	qualSeg := segmented.New([]string{"Compact", "Balanced", "Maximum"}, func(i int) { quality = i })
	qualSeg.SetSelected(quality)

	convertBtn := button.NewWithIcon("Convert All", ftheme.MediaPlayIcon(), nil)
	convertBtn.Importance = widget.HighImportance
	convertBtn.OnTapped = func() {
		if converting || len(queue) == 0 {
			return
		}
		converting = true
		convertBtn.Disable()
		prog.SetValue(0)
		qualNames := []string{"compact", "balanced", "maximum"}
		logText.SetText(fmt.Sprintf("Converting %d file(s) to %s (%s)…", len(queue), format, qualNames[quality]))
		go func() {
			for i := range queue {
				idx := i
				fyne.Do(func() {
					queue[idx].status = "Converting"
					renderQueue()
				})
				time.Sleep(450 * time.Millisecond)
				fyne.Do(func() {
					queue[idx].status = "Done"
					prog.SetValue(float64(idx+1) / float64(len(queue)))
					renderQueue()
				})
			}
			fyne.Do(func() {
				converting = false
				convertBtn.Enable()
				logText.SetText(fmt.Sprintf("Done! Converted %d file(s) to %s.", len(queue), format))
			})
		}()
	}

	addBtn := button.NewWithIcon("Add Image", ftheme.ContentAddIcon(), addImage)
	sw := toggle.NewThemeSwitch(func(v bool) {
		light = v
		applyTheme()
	})
	hdr := header.NewActionHeader(
		container.NewHBox(widget.NewLabelWithStyle("Batch Converter", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewCenter(countBadge)),
		sw, addBtn, convertBtn,
	)

	left := surface.WorkspacePanel(widget.NewLabelWithStyle("Queue", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewVScroll(queueBox))
	right := surface.WorkspacePanel(widget.NewLabelWithStyle("Output Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewVBox(
			widget.NewLabel("Format"),
			container.NewGridWithColumns(3, tiles[0], tiles[1], tiles[2]),
			widget.NewLabel("Quality"),
			qualSeg,
			widget.NewLabel("Progress"),
			prog,
			widget.NewLabel("Log"),
			terminal.New(logText),
		))
	renderQueue()

	content := container.NewBorder(container.NewPadded(hdr), nil, nil, nil, container.NewGridWithColumns(2, left, right))
	w.SetContent(container.NewPadded(content))
	w.ShowAndRun()
}
