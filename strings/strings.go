// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package strings provides pluggable localization for generic labels and
// validation messages inside toneui components.
package strings

import (
	"fmt"
	stdstrings "strings"
	"sync"
)

// Localizer resolves a message key with optional template data.
type Localizer func(key string, data ...map[string]any) string

var (
	mu        sync.RWMutex
	localizer Localizer
)

// SetLocalizer configures the function used to translate built-in component
// strings. Passing nil restores the default English fallback.
func SetLocalizer(fn Localizer) {
	mu.Lock()
	defer mu.Unlock()
	localizer = fn
}

// L translates key using the configured localizer, or falls back to key with
// simple {{.Field}} template substitution.
func L(key string, data ...map[string]any) string {
	mu.RLock()
	fn := localizer
	mu.RUnlock()
	if fn != nil {
		return fn(key, data...)
	}
	result := key
	if len(data) > 0 && data[0] != nil {
		for k, v := range data[0] {
			result = stdstrings.ReplaceAll(result, "{{."+k+"}}", fmt.Sprint(v))
		}
	}
	return result
}
