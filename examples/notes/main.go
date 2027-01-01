// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Example notes demonstrates a clean note-taking app built with toneui.
package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	"github.com/toneflow-app/toneui/folderpicker"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/split"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/toggle"
)

type note struct {
	title string
	body  string
}

func wordCount(s string) int {
	return len(strings.Fields(s))
}

func main() {
	a := app.New()
	light := false
	applyTheme := func() {
		a.Settings().SetTheme(theme.Theme{Light: light, Inter: true, Palette: theme.DefaultColorTheme})
	}
	applyTheme()

	w := a.NewWindow("toneui — Notes")
	w.Resize(fyne.NewSize(900, 600))

	notes := []note{
		{title: "Welcome", body: "Write thoughts, drafts, or meeting notes here.\n\nUse the sidebar to switch notes, search, or export everything to a folder."},
		{title: "Release Checklist", body: "- Run go vet and go test\n- Regenerate component screenshots\n- Tag and publish release"},
		{title: "UI Ideas", body: "Explore Catppuccin and Everforest themes in both light and dark modes."},
	}
	selected := 0

	search := input.NewEntry()
	search.SetPlaceHolder("Search notes…")
	listBox := container.NewVBox()
	titleEntry := input.NewEntry()
	bodyEntry := input.NewMultiLineEntry()
	bodyEntry.Wrapping = fyne.TextWrapWord
	wordsBadge := badge.New("0 words", badge.Neutral)
	editorArea := container.NewStack()

	var renderList, renderEditor func()
	createNote := func() {
		notes = append([]note{{title: "Untitled Note", body: ""}}, notes...)
		selected = 0
		renderList()
		renderEditor()
		w.Canvas().Focus(titleEntry)
	}

	titleEntry.OnChanged = func(s string) {
		if selected >= 0 && selected < len(notes) {
			notes[selected].title = s
			renderList()
		}
	}
	bodyEntry.OnChanged = func(s string) {
		if selected >= 0 && selected < len(notes) {
			notes[selected].body = s
			wordsBadge.SetText(fmt.Sprintf("%d words", wordCount(s)))
		}
	}

	deleteBtn := button.NewWithIcon("", ftheme.DeleteIcon(), func() {
		if selected < 0 || selected >= len(notes) {
			return
		}
		name := notes[selected].title
		dialog.NewConfirm("Delete Note", fmt.Sprintf("Delete %q?", name), "Delete", func(ok bool) {
			if ok {
				notes = append(notes[:selected], notes[selected+1:]...)
				if selected >= len(notes) {
					selected = len(notes) - 1
				}
				renderList()
				renderEditor()
			}
		}, w).Show()
	})
	deleteBtn.Importance = widget.LowImportance
	deleteBtn.SetControlOutline(false)

	exportBtn := button.NewWithIcon("Export", ftheme.FolderOpenIcon(), func() {
		if selected < 0 || selected >= len(notes) {
			return
		}
		folderpicker.New(w, "", func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			n := notes[selected]
			filename := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(n.title)), " ", "-") + ".md"
			target := filepath.Join(uri.Path(), filename)
			_ = os.WriteFile(target, []byte("# "+n.title+"\n\n"+n.body+"\n"), 0o644)
			dialog.ShowInformation("Exported", "Saved note to:\n"+target, w)
		}).Show()
	})

	renderList = func() {
		q := strings.ToLower(strings.TrimSpace(search.Text))
		var objs []fyne.CanvasObject
		for i := range notes {
			idx := i
			n := notes[i]
			if q != "" && !strings.Contains(strings.ToLower(n.title), q) && !strings.Contains(strings.ToLower(n.body), q) {
				continue
			}
			row := surface.NewNavigationRow(ftheme.DocumentIcon(), "", n.title, func() {
				selected = idx
				renderList()
				renderEditor()
			})
			row.SetSelected(idx == selected)
			objs = append(objs, row)
		}
		listBox.Objects = objs
		listBox.Refresh()
	}

	renderEditor = func() {
		if selected < 0 || selected >= len(notes) {
			newBtn := button.NewWithIcon("New Note", ftheme.ContentAddIcon(), createNote)
			newBtn.Importance = widget.HighImportance
			editorArea.Objects = []fyne.CanvasObject{
				surface.WorkspaceSurface(empty.New(ftheme.DocumentIcon(), "No note selected", "Select a note from the sidebar or create a new one.", newBtn)),
			}
			editorArea.Refresh()
			return
		}
		n := notes[selected]
		titleEntry.SetText(n.title)
		bodyEntry.SetText(n.body)
		wordsBadge.SetText(fmt.Sprintf("%d words", wordCount(n.body)))
		hdr := container.NewBorder(nil, nil, nil, container.NewHBox(container.NewCenter(wordsBadge), exportBtn, deleteBtn), titleEntry)
		editorArea.Objects = []fyne.CanvasObject{surface.WorkspacePanel(hdr, bodyEntry)}
		editorArea.Refresh()
	}

	search.OnChanged = func(string) { renderList() }
	newBtn := button.NewWithIcon("New", ftheme.ContentAddIcon(), createNote)
	newBtn.Importance = widget.HighImportance
	sw := toggle.NewThemeSwitch(func(v bool) {
		light = v
		applyTheme()
	})
	sideHeader := container.NewVBox(container.NewBorder(nil, nil, widget.NewLabelWithStyle("Notes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), newBtn), search)
	sidebar := surface.WorkspacePanel(sideHeader, container.NewBorder(nil, sw, nil, nil, container.NewVScroll(listBox)))

	renderList()
	renderEditor()

	sp := container.NewHSplit(sidebar, editorArea)
	sp.Offset = 0.30
	w.SetContent(container.NewPadded(split.WithHiddenDivider(sp)))
	w.ShowAndRun()
}
