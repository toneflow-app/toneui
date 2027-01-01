// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Example tasks demonstrates a simple task manager built with toneui.
package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/badge"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/dialog"
	"github.com/toneflow-app/toneui/empty"
	"github.com/toneflow-app/toneui/header"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/modal"
	"github.com/toneflow-app/toneui/progress"
	"github.com/toneflow-app/toneui/segmented"
	"github.com/toneflow-app/toneui/selectmenu"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/toggle"
)

type task struct {
	title    string
	priority badge.Variant
	prioText string
	done     bool
}

func main() {
	a := app.New()
	light := false
	applyTheme := func() {
		a.Settings().SetTheme(theme.Theme{Light: light, Inter: true, Palette: theme.DefaultColorTheme})
	}
	applyTheme()

	w := a.NewWindow("toneui — Tasks")
	w.Resize(fyne.NewSize(760, 560))

	items := []task{
		{title: "Review pull request #42", priority: badge.Error, prioText: "High"},
		{title: "Update release notes for v0.3", priority: badge.Warning, prioText: "Medium"},
		{title: "Prepare demo screenshots", priority: badge.Neutral, prioText: "Low", done: true},
		{title: "Refactor theme token docs", priority: badge.Neutral, prioText: "Low"},
	}
	filter := 0 // 0=All, 1=Active, 2=Done
	selected := -1

	listBox := container.NewVBox()
	countBadge := badge.NewCount(len(items))
	prog := progress.New()
	progLabel := widget.NewLabel("")
	progLabel.Importance = widget.LowImportance

	priorityFor := func(label string) badge.Variant {
		switch label {
		case "High":
			return badge.Error
		case "Low":
			return badge.Neutral
		default:
			return badge.Warning
		}
	}

	var render func()
	openTaskModal := func(modalTitle, confirmLabel string, initial task, onSave func(updated task)) {
		entry := input.NewEntry()
		entry.SetPlaceHolder("Describe the task…")
		entry.SetText(initial.title)
		entry.Validator = func(s string) error {
			if strings.TrimSpace(s) == "" {
				return fmt.Errorf("enter a task title")
			}
			return nil
		}
		prioSelect := selectmenu.New([]string{"High", "Medium", "Low"}, nil)
		defaultPrio := initial.prioText
		if defaultPrio == "" {
			defaultPrio = "Medium"
		}
		prioSelect.SetSelected(defaultPrio)

		var popup *widget.PopUp
		dismiss := func() { popup.Hide() }
		cancel := button.New("Cancel", dismiss)
		save := button.New(confirmLabel, func() {
			if entry.Validate() != nil {
				return
			}
			p := prioSelect.Selected
			onSave(task{
				title:    strings.TrimSpace(entry.Text),
				priority: priorityFor(p),
				prioText: p,
				done:     initial.done,
			})
			dismiss()
		})
		save.Importance = widget.HighImportance
		updateSave := func() {
			if entry.Validate() == nil {
				save.Enable()
			} else {
				save.Disable()
			}
		}
		entry.OnChanged = func(string) { updateSave() }
		body := container.NewVBox(
			widget.NewLabel("Task title"),
			entry,
			widget.NewLabel("Priority"),
			prioSelect,
		)
		popup = modal.NewWindow(modalTitle, ftheme.DocumentSaveIcon(), body, modal.Actions(nil, cancel, save), dismiss, w)
		updateSave()
		popup.Show()
		w.Canvas().Focus(entry)
	}

	openNewTask := func() {
		openTaskModal("New Task", "Add Task", task{prioText: "Medium"}, func(t task) {
			items = append([]task{t}, items...)
			render()
		})
	}

	render = func() {
		doneCount := 0
		for _, it := range items {
			if it.done {
				doneCount++
			}
		}
		ratio := 0.0
		if len(items) > 0 {
			ratio = float64(doneCount) / float64(len(items))
		}
		prog.SetValue(ratio)
		progLabel.SetText(fmt.Sprintf("%d of %d completed", doneCount, len(items)))
		countBadge.SetText(fmt.Sprintf("%d", len(items)-doneCount))

		var objs []fyne.CanvasObject
		for i := range items {
			idx := i
			it := items[i]
			if filter == 1 && it.done {
				continue
			}
			if filter == 2 && !it.done {
				continue
			}
			chk := toggle.NewCheck(it.title)
			chk.SetChecked(it.done)
			chk.OnChanged = func(v bool) {
				items[idx].done = v
				render()
			}
			prio := badge.New(it.prioText, it.priority)
			edit := button.NewWithIcon("", ftheme.DocumentCreateIcon(), func() {
				openTaskModal("Edit Task", "Save Changes", items[idx], func(updated task) {
					items[idx] = updated
					render()
				})
			})
			edit.Importance = widget.LowImportance
			edit.SetControlOutline(false)
			del := button.NewWithIcon("", ftheme.DeleteIcon(), func() {
				dialog.NewConfirm("Delete Task", fmt.Sprintf("Delete %q?", it.title), "Delete", func(ok bool) {
					if ok {
						items = append(items[:idx], items[idx+1:]...)
						if selected == idx {
							selected = -1
						}
						render()
					}
				}, w).Show()
			})
			del.Importance = widget.LowImportance
			del.SetControlOutline(false)

			row := surface.NewRow()
			row.Apply(surface.RowState{Selected: idx == selected, Alternate: len(objs)%2 == 1})
			content := container.NewBorder(nil, nil, nil, container.NewHBox(container.NewCenter(prio), edit, del), chk)
			objs = append(objs, container.NewStack(row.Background, row.Focus, container.NewPadded(content)))
		}
		if len(objs) == 0 {
			add := button.NewWithIcon("New Task", ftheme.ContentAddIcon(), openNewTask)
			add.Importance = widget.HighImportance
			objs = append(objs, empty.New(ftheme.DocumentIcon(), "No matching tasks", "Create a new task or switch the filter above.", add))
		}
		listBox.Objects = objs
		listBox.Refresh()
	}

	sw := toggle.NewThemeSwitch(func(v bool) {
		light = v
		applyTheme()
		render()
	})
	addBtn := button.NewWithIcon("New Task", ftheme.ContentAddIcon(), openNewTask)
	addBtn.Importance = widget.HighImportance
	seg := segmented.New([]string{"All", "Active", "Done"}, func(i int) {
		filter = i
		render()
	})
	hdr := header.NewActionHeader(
		container.NewHBox(widget.NewLabelWithStyle("Tasks", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), container.NewCenter(countBadge)),
		sw,
		addBtn,
	)
	statusBar := container.NewBorder(nil, nil, nil, progLabel, container.NewVBox(prog))
	panel := surface.WorkspacePanel(container.NewVBox(hdr, seg, statusBar), container.NewVScroll(listBox))
	render()

	w.SetContent(container.NewPadded(panel))
	w.ShowAndRun()
}
