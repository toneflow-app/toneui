// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Example pomodoro demonstrates a focus timer built with toneui.
package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/modal"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/toggle"
)

func main() {
	a := app.New()
	light := false
	applyTheme := func() {
		a.Settings().SetTheme(theme.Theme{Light: light, Inter: true, Palette: theme.DefaultColorTheme})
	}
	applyTheme()

	w := a.NewWindow("toneui — Pomodoro")
	w.Resize(fyne.NewSize(460, 480))

	durations := []int{25, 5, 15} // minutes
	mode := 0
	total := durations[mode] * 60
	remaining := total
	running := false
	var stop chan struct{}

	ring := progress.NewRing()
	statusBadge := badge.New("Ready", badge.Neutral)
	startBtn := button.NewWithIcon("Start", ftheme.MediaPlayIcon(), nil)
	startBtn.Importance = widget.HighImportance

	updateRing := func() {
		mins := remaining / 60
		secs := remaining % 60
		frac := 0.0
		if total > 0 {
			frac = 1 - float64(remaining)/float64(total)
		}
		ring.SetValue(frac, fmt.Sprintf("%02d:%02d", mins, secs))
	}
	updateRing()

	stopTimer := func() {
		if stop != nil {
			close(stop)
			stop = nil
		}
		running = false
		startBtn.SetText("Start")
		startBtn.SetIcon(ftheme.MediaPlayIcon())
	}

	reset := func() {
		stopTimer()
		total = durations[mode] * 60
		remaining = total
		statusBadge.SetText("Ready")
		statusBadge.SetVariant(badge.Neutral)
		updateRing()
	}

	startBtn.OnTapped = func() {
		if running {
			stopTimer()
			statusBadge.SetText("Paused")
			statusBadge.SetVariant(badge.Warning)
			return
		}
		if remaining <= 0 {
			remaining = total
		}
		running = true
		startBtn.SetText("Pause")
		startBtn.SetIcon(ftheme.MediaPauseIcon())
		statusBadge.SetText("Running")
		statusBadge.SetVariant(badge.Primary)
		ch := make(chan struct{})
		stop = ch
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ch:
					return
				case <-ticker.C:
					fyne.Do(func() {
						if !running {
							return
						}
						remaining--
						updateRing()
						if remaining <= 0 {
							stopTimer()
							statusBadge.SetText("Done")
							statusBadge.SetVariant(badge.Success)
						}
					})
				}
			}
		}()
	}

	resetBtn := button.NewWithIcon("Reset", ftheme.ViewRefreshIcon(), reset)
	seg := segmented.New([]string{"Focus", "Short Break", "Long Break"}, func(i int) {
		mode = i
		reset()
	})
	settingsBtn := button.NewWithIcon("", ftheme.SettingsIcon(), func() {
		focusStep := input.NewNumberStepper(float64(durations[0]), 1, 1, 90, "min", nil)
		shortStep := input.NewNumberStepper(float64(durations[1]), 1, 1, 30, "min", nil)
		longStep := input.NewNumberStepper(float64(durations[2]), 1, 1, 60, "min", nil)
		body := container.NewVBox(
			widget.NewLabel("Focus duration"), focusStep.Content(),
			widget.NewLabel("Short break"), shortStep.Content(),
			widget.NewLabel("Long break"), longStep.Content(),
		)
		var popup *widget.PopUp
		dismiss := func() { popup.Hide() }
		save := button.New("Save", func() {
			durations[0] = int(focusStep.Value())
			durations[1] = int(shortStep.Value())
			durations[2] = int(longStep.Value())
			reset()
			dismiss()
		})
		save.Importance = widget.HighImportance
		popup = modal.NewWindow("Timer Durations", ftheme.SettingsIcon(), body,
			modal.Actions(nil, button.New("Cancel", dismiss), save), dismiss, w)
		popup.Show()
	})
	settingsBtn.Importance = widget.LowImportance
	settingsBtn.SetControlOutline(false)

	sw := toggle.NewThemeSwitch(func(v bool) {
		light = v
		applyTheme()
	})

	top := container.NewBorder(nil, nil, container.NewCenter(statusBadge), container.NewHBox(sw, settingsBtn))
	controls := surface.CompactWorkspacePanel(container.NewHBox(layout.NewSpacer(), resetBtn, startBtn, layout.NewSpacer()))
	body := container.NewVBox(
		top,
		container.New(layout.NewCustomPaddedLayout(16, 16, 0, 0), seg),
		container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(190), ring)),
		layout.NewSpacer(),
		controls,
	)

	w.SetContent(container.NewPadded(surface.WorkspaceSurface(body)))
	w.ShowAndRun()
}
