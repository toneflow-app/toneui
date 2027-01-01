//go:build !darwin

// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package shortcuts

import "fyne.io/fyne/v2"

func formatShortcut(mod fyne.KeyModifier, key string) string {
	text := ""
	if mod&fyne.KeyModifierControl != 0 {
		text += "Ctrl+"
	}
	if mod&fyne.KeyModifierAlt != 0 {
		text += "Alt+"
	}
	if mod&fyne.KeyModifierShift != 0 {
		text += "Shift+"
	}
	if mod&fyne.KeyModifierSuper != 0 {
		text += "Win+"
	}
	return text + key
}
