// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

package theme

import "github.com/toneflow-app/toneui/colorutil"

// Selected rows mix this much of the accent into the primary panel.
const (
	darkSelection  = .24
	lightSelection = .14
)

// builtinColorThemes returns the 9 built-in flat color themes.
func builtinColorThemes() []ColorTheme {
	return []ColorTheme{
		{
			ID: DefaultColorTheme, Name: "Default",
			Dark: PaletteSeed{Dark: true,
				Background: 0x181a1e, TimelineCanvas: 0x15171b, TimelineGrid: 0x2c3038, PrimaryPanel: 0x1e2126, Panel: 0x24272d, Control: 0x2d3138,
				Border: 0x383d46, Separator: 0x444a55, Foreground: 0xe5e7eb, Secondary: 0x9299a5, Disabled: 0x6b7280, DisabledButton: 0x262a30,
				Accent: 0xf47b35, AccentPressed: 0xc85d1f, Hyperlink: 0xf89a63, OnAccent: 0xffffff, Selection: 0x4e382f, CreatorAccent: 0x8b5cf6,
				FolderIcon: 0xd0a56b, Success: 0x86b893, Warning: 0xd8b572, Error: 0xe59a9f, InputError: 0xe5484d},
			Light: PaletteSeed{
				Background: 0xe4e7eb, TimelineCanvas: 0xe3e6eb, TimelineGrid: 0xc9ced6, PrimaryPanel: 0xf1f3f5, Panel: 0xe9ecf0, Control: 0xfafbfc,
				Border: 0xc8cdd5, Separator: 0xc8cdd5, Foreground: 0x242830, Secondary: 0x626b78, Disabled: 0x9aa1ac, DisabledButton: 0xeef0f3,
				Accent: 0x1677d2, AccentPressed: 0x0f5aa3, Hyperlink: 0x0f5aa3, OnAccent: 0xffffff, Selection: 0xdae8f6, CreatorAccent: 0x8b5cf6,
				FolderIcon: 0xa97942, Success: 0x2f6b45, Warning: 0xa07126, Error: 0x8b2e2e, InputError: 0xe5484d},
		},
		{
			ID: "ayu", Name: "Ayu",
			Dark: PaletteSeed{Dark: true,
				Background: 0x0d1017, TimelineCanvas: 0x0a0d12, TimelineGrid: 0x1d222c, PrimaryPanel: 0x10141c, Panel: 0x141922, Control: 0x1a1f29,
				Border: 0x262c38, Separator: 0x2f3644, Foreground: 0xbfbdb6, Secondary: 0x8a8f98, Disabled: 0x5c6370, DisabledButton: 0x131720,
				Accent: 0xe6b450, AccentPressed: 0xc99a3a, Hyperlink: 0xf0c674, OnAccent: 0x0d1017, Selection: colorutil.SelectionTint(0xe6b450, 0x10141c, darkSelection), CreatorAccent: 0xd2a6ff,
				FolderIcon: 0xe6b673, Success: 0xaad94c, Warning: 0xffb454, Error: 0xf07178, InputError: 0xf26d78},
			Light: PaletteSeed{
				Background: 0xeceef0, TimelineCanvas: 0xf0f1f3, TimelineGrid: 0xdcdfe3, PrimaryPanel: 0xfcfcfc, Panel: 0xf4f5f6, Control: 0xffffff,
				Border: 0xd8dbdf, Separator: 0xd8dbdf, Foreground: 0x5c6166, Secondary: 0x8a9199, Disabled: 0xadb2b8, DisabledButton: 0xf0f1f3,
				Accent: 0xf29718, AccentPressed: 0xd17f00, Hyperlink: 0xb86e00, OnAccent: 0x2a2f36, Selection: colorutil.SelectionTint(0xf29718, 0xfcfcfc, lightSelection), CreatorAccent: 0xa37acc,
				FolderIcon: 0xc98a3d, Success: 0x6c9000, Warning: 0xb07800, Error: 0xe65050, InputError: 0xe65050},
		},
		{
			ID: "catppuccin", Name: "Catppuccin",
			Dark: PaletteSeed{Dark: true,
				Background: 0x181825, TimelineCanvas: 0x11111b, TimelineGrid: 0x2a2b3c, PrimaryPanel: 0x1e1e2e, Panel: 0x24243a, Control: 0x313244,
				Border: 0x45475a, Separator: 0x585b70, Foreground: 0xcdd6f4, Secondary: 0xa6adc8, Disabled: 0x6c7086, DisabledButton: 0x1f1f30,
				Accent: 0xcba6f7, AccentPressed: 0xb48ee6, Hyperlink: 0xb4befe, OnAccent: 0x1e1e2e, Selection: colorutil.SelectionTint(0xcba6f7, 0x1e1e2e, darkSelection), CreatorAccent: 0x89b4fa,
				FolderIcon: 0xf9e2af, Success: 0xa6e3a1, Warning: 0xf9e2af, Error: 0xf38ba8, InputError: 0xf38ba8},
			Light: PaletteSeed{
				Background: 0xdce0e8, TimelineCanvas: 0xe6e9ef, TimelineGrid: 0xccd0da, PrimaryPanel: 0xeff1f5, Panel: 0xe6e9ef, Control: 0xf6f7fa,
				Border: 0xbcc0cc, Separator: 0xbcc0cc, Foreground: 0x4c4f69, Secondary: 0x6c6f85, Disabled: 0x9ca0b0, DisabledButton: 0xe6e9ef,
				Accent: 0x8839ef, AccentPressed: 0x7028d4, Hyperlink: 0x7028d4, OnAccent: 0xffffff, Selection: colorutil.SelectionTint(0x8839ef, 0xeff1f5, lightSelection), CreatorAccent: 0x1e66f5,
				FolderIcon: 0xdf8e1d, Success: 0x40a02b, Warning: 0xdf8e1d, Error: 0xd20f39, InputError: 0xd20f39},
		},
		{
			ID: "rose-pine", Name: "Rosé Pine",
			Dark: PaletteSeed{Dark: true,
				Background: 0x191724, TimelineCanvas: 0x16141f, TimelineGrid: 0x2a273f, PrimaryPanel: 0x1f1d2e, Panel: 0x232136, Control: 0x26233a,
				Border: 0x403d52, Separator: 0x524f67, Foreground: 0xe0def4, Secondary: 0x908caa, Disabled: 0x6e6a86, DisabledButton: 0x1c1a29,
				Accent: 0xebbcba, AccentPressed: 0xd9a3a1, Hyperlink: 0xf2cdcb, OnAccent: 0x191724, Selection: colorutil.SelectionTint(0xebbcba, 0x1f1d2e, darkSelection), CreatorAccent: 0xc4a7e7,
				FolderIcon: 0xf6c177, Success: 0x9ccfd8, Warning: 0xf6c177, Error: 0xeb6f92, InputError: 0xeb6f92},
			Light: PaletteSeed{
				Background: 0xf2e9e1, TimelineCanvas: 0xf4ede8, TimelineGrid: 0xe4ddd8, PrimaryPanel: 0xfaf4ed, Panel: 0xf4ede8, Control: 0xfffaf3,
				Border: 0xdfdad9, Separator: 0xdfdad9, Foreground: 0x575279, Secondary: 0x797593, Disabled: 0x9893a5, DisabledButton: 0xf2e9e1,
				Accent: 0xb4637a, AccentPressed: 0x9a4f65, Hyperlink: 0x9a4f65, OnAccent: 0xfffaf3, Selection: colorutil.SelectionTint(0xb4637a, 0xfaf4ed, lightSelection), CreatorAccent: 0x907aa9,
				FolderIcon: 0xd08a2a, Success: 0x56949f, Warning: 0xc27c1a, Error: 0xb4475f, InputError: 0xb4475f},
		},
		{
			ID: "everforest", Name: "Everforest",
			Dark: PaletteSeed{Dark: true,
				Background: 0x232a2e, TimelineCanvas: 0x1e2326, TimelineGrid: 0x374145, PrimaryPanel: 0x2d353b, Panel: 0x343f44, Control: 0x3d484d,
				Border: 0x475258, Separator: 0x4f585e, Foreground: 0xd3c6aa, Secondary: 0x9da9a0, Disabled: 0x7a8478, DisabledButton: 0x2f383d,
				Accent: 0xa7c080, AccentPressed: 0x8fa86a, Hyperlink: 0xb9cf95, OnAccent: 0x232a2e, Selection: colorutil.SelectionTint(0xa7c080, 0x2d353b, darkSelection), CreatorAccent: 0x7fbbb3,
				FolderIcon: 0xdbbc7f, Success: 0x83c092, Warning: 0xdbbc7f, Error: 0xe67e80, InputError: 0xe67e80},
			Light: PaletteSeed{
				Background: 0xefebd4, TimelineCanvas: 0xf4f0d9, TimelineGrid: 0xe0dcc7, PrimaryPanel: 0xfdf6e3, Panel: 0xf4f0d9, Control: 0xfffbef,
				Border: 0xe0dcc7, Separator: 0xe0dcc7, Foreground: 0x5c6a72, Secondary: 0x829181, Disabled: 0xa6b0a0, DisabledButton: 0xf4f0d9,
				Accent: 0x8da101, AccentPressed: 0x768a00, Hyperlink: 0x6f8000, OnAccent: 0x2d353b, Selection: colorutil.SelectionTint(0x8da101, 0xfdf6e3, lightSelection), CreatorAccent: 0x35a77c,
				FolderIcon: 0xdfa000, Success: 0x35a77c, Warning: 0xc28a00, Error: 0xf85552, InputError: 0xf85552},
		},
		{
			ID: "tokyo-night", Name: "Tokyo Night",
			Dark: PaletteSeed{Dark: true,
				Background: 0x16161e, TimelineCanvas: 0x13131a, TimelineGrid: 0x24283b, PrimaryPanel: 0x1a1b26, Panel: 0x1f2030, Control: 0x292e42,
				Border: 0x343a52, Separator: 0x414868, Foreground: 0xc0caf5, Secondary: 0xa9b1d6, Disabled: 0x565f89, DisabledButton: 0x1c1d29,
				Accent: 0x7aa2f7, AccentPressed: 0x5f87e0, Hyperlink: 0x7dcfff, OnAccent: 0x16161e, Selection: colorutil.SelectionTint(0x7aa2f7, 0x1a1b26, darkSelection), CreatorAccent: 0xbb9af7,
				FolderIcon: 0xe0af68, Success: 0x9ece6a, Warning: 0xe0af68, Error: 0xf7768e, InputError: 0xf7768e},
			Light: PaletteSeed{
				Background: 0xd5d8e2, TimelineCanvas: 0xdcdfe7, TimelineGrid: 0xc8ccda, PrimaryPanel: 0xe9eaf0, Panel: 0xe1e2e7, Control: 0xf4f5f8,
				Border: 0xc4c8da, Separator: 0xc4c8da, Foreground: 0x2e4f9e, Secondary: 0x5566a3, Disabled: 0x9aa0c0, DisabledButton: 0xdfe1e8,
				Accent: 0x2e7de9, AccentPressed: 0x1f63c4, Hyperlink: 0x1f63c4, OnAccent: 0xffffff, Selection: colorutil.SelectionTint(0x2e7de9, 0xe9eaf0, lightSelection), CreatorAccent: 0x9854f1,
				FolderIcon: 0x8c6c3e, Success: 0x587539, Warning: 0x8c6c3e, Error: 0xf52a65, InputError: 0xf52a65},
		},
		{
			ID: "gruvbox", Name: "Gruvbox",
			Dark: PaletteSeed{Dark: true,
				Background: 0x1d2021, TimelineCanvas: 0x191b1c, TimelineGrid: 0x363230, PrimaryPanel: 0x282828, Panel: 0x32302f, Control: 0x3c3836,
				Border: 0x504945, Separator: 0x665c54, Foreground: 0xebdbb2, Secondary: 0xa89984, Disabled: 0x7c6f64, DisabledButton: 0x2a2827,
				Accent: 0xfabd2f, AccentPressed: 0xd79921, Hyperlink: 0xfcce5e, OnAccent: 0x282828, Selection: colorutil.SelectionTint(0xfabd2f, 0x282828, darkSelection), CreatorAccent: 0xfe8019,
				FolderIcon: 0xd79921, Success: 0xb8bb26, Warning: 0xfabd2f, Error: 0xfb4934, InputError: 0xfb4934},
			Light: PaletteSeed{
				Background: 0xeee0b7, TimelineCanvas: 0xf4e8c1, TimelineGrid: 0xe0d0a6, PrimaryPanel: 0xfbf1c7, Panel: 0xf4e8c1, Control: 0xf9f5d7,
				Border: 0xd5c4a1, Separator: 0xd5c4a1, Foreground: 0x3c3836, Secondary: 0x7c6f64, Disabled: 0xa89984, DisabledButton: 0xf2e5bc,
				Accent: 0xb57614, AccentPressed: 0x9a630e, Hyperlink: 0x9a630e, OnAccent: 0xfbf1c7, Selection: colorutil.SelectionTint(0xb57614, 0xfbf1c7, lightSelection), CreatorAccent: 0xaf3a03,
				FolderIcon: 0xb57614, Success: 0x79740e, Warning: 0xb57614, Error: 0x9d0006, InputError: 0xcc241d},
		},
		{
			ID: "solarized", Name: "Solarized",
			Dark: PaletteSeed{Dark: true,
				Background: 0x00252e, TimelineCanvas: 0x002029, TimelineGrid: 0x0a3440, PrimaryPanel: 0x002b36, Panel: 0x073642, Control: 0x0d3d4a,
				Border: 0x1b4b57, Separator: 0x2a5a66, Foreground: 0xa3b0b0, Secondary: 0x8a9b9d, Disabled: 0x586e75, DisabledButton: 0x04303b,
				Accent: 0x268bd2, AccentPressed: 0x1f72ad, Hyperlink: 0x4aa3e0, OnAccent: 0xfdf6e3, Selection: colorutil.SelectionTint(0x268bd2, 0x002b36, darkSelection), CreatorAccent: 0x6c71c4,
				FolderIcon: 0xb58900, Success: 0x859900, Warning: 0xb58900, Error: 0xdc322f, InputError: 0xdc322f},
			Light: PaletteSeed{
				Background: 0xeee8d5, TimelineCanvas: 0xf5efdc, TimelineGrid: 0xe2dbc5, PrimaryPanel: 0xfdf6e3, Panel: 0xf5efdc, Control: 0xfffbf0,
				Border: 0xd9d2bc, Separator: 0xd9d2bc, Foreground: 0x4f646b, Secondary: 0x657b83, Disabled: 0x93a1a1, DisabledButton: 0xeee8d5,
				Accent: 0x268bd2, AccentPressed: 0x1f72ad, Hyperlink: 0x1f72ad, OnAccent: 0xfdf6e3, Selection: colorutil.SelectionTint(0x268bd2, 0xfdf6e3, lightSelection), CreatorAccent: 0x6c71c4,
				FolderIcon: 0xb58900, Success: 0x859900, Warning: 0xb58900, Error: 0xdc322f, InputError: 0xdc322f},
		},
		{
			ID: "flexoki", Name: "Flexoki",
			Dark: PaletteSeed{Dark: true,
				Background: 0x100f0f, TimelineCanvas: 0x0b0a0a, TimelineGrid: 0x282726, PrimaryPanel: 0x1c1b1a, Panel: 0x232221, Control: 0x282726,
				Border: 0x343331, Separator: 0x403e3c, Foreground: 0xcecdc3, Secondary: 0x878580, Disabled: 0x575653, DisabledButton: 0x1c1b1a,
				Accent: 0x3aa99f, AccentPressed: 0x24837b, Hyperlink: 0x5abdac, OnAccent: 0x100f0f, Selection: colorutil.SelectionTint(0x3aa99f, 0x1c1b1a, darkSelection), CreatorAccent: 0x8b7ec8,
				FolderIcon: 0xd0a215, Success: 0x879a39, Warning: 0xd0a215, Error: 0xd14d41, InputError: 0xd14d41},
			Light: PaletteSeed{
				Background: 0xe6e4d9, TimelineCanvas: 0xf2f0e5, TimelineGrid: 0xdad8ce, PrimaryPanel: 0xfffcf0, Panel: 0xf2f0e5, Control: 0xfffef8,
				Border: 0xcecdc3, Separator: 0xcecdc3, Foreground: 0x100f0f, Secondary: 0x6f6e69, Disabled: 0xb7b5ac, DisabledButton: 0xf2f0e5,
				Accent: 0x24837b, AccentPressed: 0x1c6c66, Hyperlink: 0x1c6c66, OnAccent: 0xfffcf0, Selection: colorutil.SelectionTint(0x24837b, 0xfffcf0, lightSelection), CreatorAccent: 0x5e409d,
				FolderIcon: 0xad8301, Success: 0x66800b, Warning: 0xad8301, Error: 0xaf3029, InputError: 0xaf3029},
		},
	}
}
