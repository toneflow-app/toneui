// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package modal_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/modal"
)

func TestModalActionsShareSizeAndAlignment(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()

	hidden := button.New("Decline", nil)
	hidden.Hide()
	long := button.New("Download a considerably longer update", nil)
	leading := widget.NewLabel("Leading")
	footer := modal.Actions(leading, button.New("OK", nil), hidden, long)

	var trailing *fyne.Container
	for _, obj := range footer.Objects {
		if box, ok := obj.(*fyne.Container); ok {
			trailing = box
		}
	}
	if trailing == nil || len(trailing.Objects) != 2 {
		t.Fatal("hidden buttons were not omitted from modal actions")
	}
	if sz := trailing.Objects[0].MinSize(); sz.Width != modal.ActionMinWidth || sz.Height != modal.ActionHeight {
		t.Fatalf("short action size = %v", sz)
	}
	if sz := trailing.Objects[1].MinSize(); sz.Width < long.MinSize().Width || sz.Width <= modal.ActionMinWidth {
		t.Fatalf("long action was clipped: %v", sz)
	}
	footer.Resize(fyne.NewSize(600, 40))
	if trailing.Position().X+trailing.Size().Width != 600 || leading.Position().X != 0 {
		t.Fatal("modal actions are not aligned to the trailing edge")
	}
}
