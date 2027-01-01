// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package strings_test

import (
	"testing"

	uistrings "github.com/toneflow-app/toneui/strings"
)

func TestFallbackAndCustomLocalizer(t *testing.T) {
	uistrings.SetLocalizer(nil)
	got := uistrings.L("Enter a value from {{.Minimum}} to {{.Maximum}}", map[string]any{
		"Minimum": 1,
		"Maximum": 10,
	})
	if got != "Enter a value from 1 to 10" {
		t.Fatalf("got %q, want %q", got, "Enter a value from 1 to 10")
	}

	uistrings.SetLocalizer(func(key string, _ ...map[string]any) string {
		if key == "Close" {
			return "Fechar"
		}
		return key
	})
	defer uistrings.SetLocalizer(nil)
	if got := uistrings.L("Close"); got != "Fechar" {
		t.Fatalf("got %q, want %q", got, "Fechar")
	}
}
