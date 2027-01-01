# toneui

Reusable, customizable [Fyne.io](https://fyne.io) UI components and built-in flat color themes extracted from [Tone Flow](https://github.com/toneflow-app).

- **Go**: `1.27`
- **Fyne**: `fyne.io/fyne/v2 v2.8.3`
- **License**: [Apache 2.0](LICENSE)
- **Typography**: Embedded [Inter](theme/fonts/inter/LICENSE.txt) (SIL OFL 1.1)

## Installation

```bash
go get github.com/toneflow-app/toneui
```

## Quick Start

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/menu"
	"github.com/toneflow-app/toneui/theme"
)

func main() {
	a := app.New()
	a.Settings().SetTheme(theme.Theme{
		Light:   false,
		Inter:   true,
		Palette: theme.DefaultColorTheme,
	})
	menu.UseForSelectMenu()

	primary := button.New("Get Started", func() {})
	primary.Importance = widget.HighImportance

	w := a.NewWindow("toneui")
	w.Resize(fyne.NewSize(420, 200))
	w.SetContent(container.NewCenter(primary))
	w.ShowAndRun()
}
```

Run the interactive gallery to explore all components and built-in themes:

```bash
go run ./examples/gallery
```

For full runnable mini-apps (`tasks`, `pomodoro`, `notes`, `converter`) with light & dark screenshots, see [examples/README.md](examples/README.md).

## Built-in Themes

`toneui` ships with **9 flat color themes**, each with calibrated dark and light palettes checked for contrast:

`default` · `ayu` · `catppuccin` · `rose-pine` · `everforest` · `tokyo-night` · `gruvbox` · `solarized` · `flexoki`

| Light Mode | Dark Mode |
|---|---|
| ![Themes light](docs/screenshots/themes-light.png) | ![Themes dark](docs/screenshots/themes-dark.png) |

## Components

Every component lives in its own focused subpackage under `github.com/toneflow-app/toneui/<package>`.

### `button`
Buttons with quiet resting outlines, shortcut routing, pointer cursors, tooltips, help/close/macOS close buttons, and active-state choice buttons.

| Light | Dark |
|---|---|
| ![Button light](docs/screenshots/button-light.png) | ![Button dark](docs/screenshots/button-dark.png) |

### `slider`
Rounded native Fyne slider keeping keyboard, focus, and pointer behavior.

| Light | Dark |
|---|---|
| ![Slider light](docs/screenshots/slider-light.png) | ![Slider dark](docs/screenshots/slider-dark.png) |

### `jogslider`
Self-centering jog slider with ticked track, nudge arrows, and spring-back pill thumb for values without a maximum.

| Light | Dark |
|---|---|
| ![JogSlider light](docs/screenshots/jogslider-light.png) | ![JogSlider dark](docs/screenshots/jogslider-dark.png) |

### `parameter`
Bounded `Parameter` (slider + value field) and unbounded `Jog` (jog slider + value field), stacked or inline.

| Light | Dark |
|---|---|
| ![Parameter light](docs/screenshots/parameter-light.png) | ![Parameter dark](docs/screenshots/parameter-dark.png) |

### `segmented`
Mutually exclusive options on a single rounded track with keyboard navigation.

| Light | Dark |
|---|---|
| ![Segmented light](docs/screenshots/segmented-light.png) | ![Segmented dark](docs/screenshots/segmented-dark.png) |

### `selectmenu`
Dropdown select supporting custom display labels, option icons, disabled items, and a pluggable menu presenter (`menu.UseForSelectMenu()`).

| Light | Dark |
|---|---|
| ![SelectMenu light](docs/screenshots/selectmenu-light.png) | ![SelectMenu dark](docs/screenshots/selectmenu-dark.png) |

### `toggle`
Rounded checkbox tiles (`Tile`, `Check`, `CheckOnly`) and pill-style `ThemeSwitch`.

| Light | Dark |
|---|---|
| ![Toggle light](docs/screenshots/toggle-light.png) | ![Toggle dark](docs/screenshots/toggle-dark.png) |

### `input`
Validated text entries (`Entry`, `NewMultiLineEntry`), numeric/clock filtering, `ParseNumber`, and bounded `NumberStepper` / `Stepper`.

| Light | Dark |
|---|---|
| ![Input light](docs/screenshots/input-light.png) | ![Input dark](docs/screenshots/input-dark.png) |

### `progress`
Animated determinate bar (`Progress`), indeterminate bar (`Activity`), and circular `Ring`.

| Light | Dark |
|---|---|
| ![Progress light](docs/screenshots/progress-light.png) | ![Progress dark](docs/screenshots/progress-dark.png) |

### `tile`
Selectable option `Tile` (compact or with artwork) and wide `ChoiceCard`.

| Light | Dark |
|---|---|
| ![Tile light](docs/screenshots/tile-light.png) | ![Tile dark](docs/screenshots/tile-dark.png) |

### `tabs`
Horizontal (`New`, `NewScrollable`) and vertical sidebar (`NewSidebar`) navigation with preserved page state.

| Light | Dark |
|---|---|
| ![Tabs light](docs/screenshots/tabs-light.png) | ![Tabs dark](docs/screenshots/tabs-dark.png) |

### `surface`
Workspace panels (`Panel`, `WorkspacePanel`, `PrimaryWorkspacePanel`, `CompactWorkspacePanel`), `FloatingSurface`, `RowSurface`, `SelectionRow`, and `NavigationRow`.

| Light | Dark |
|---|---|
| ![Surface light](docs/screenshots/surface-light.png) | ![Surface dark](docs/screenshots/surface-dark.png) |

### `header`
Responsive `ActionHeader` that wraps complete action groups cleanly at narrower widths, plus `VerticalSeparator`.

| Light | Dark |
|---|---|
| ![Header light](docs/screenshots/header-light.png) | ![Header dark](docs/screenshots/header-dark.png) |

### `terminal`
Padded card surface for monospace diagnostic and console output.

| Light | Dark |
|---|---|
| ![Terminal light](docs/screenshots/terminal-light.png) | ![Terminal dark](docs/screenshots/terminal-dark.png) |

### `modal`
Framed window modals (`NewWindow`, `NewContent`), shared `Actions` footer alignment, and blocking `LoadingOverlay`.

| Light | Dark |
|---|---|
| ![Modal light](docs/screenshots/modal-light.png) | ![Modal dark](docs/screenshots/modal-dark.png) |

### `window`
In-window `TitleBar`, minimize/maximize/close `Controls`, `DragArea`, and minimum-size helpers.

| Light | Dark |
|---|---|
| ![Window light](docs/screenshots/window-light.png) | ![Window dark](docs/screenshots/window-dark.png) |

### `badge`
Compact themed pill badges (`Neutral`, `Primary`, `Success`, `Warning`, `Error`) and numeric counters (`NewCount`).

| Light | Dark |
|---|---|
| ![Badge light](docs/screenshots/badge-light.png) | ![Badge dark](docs/screenshots/badge-dark.png) |

### `empty`
Centered empty-state view with optional icon tile, title, wrapping description, and action button.

| Light | Dark |
|---|---|
| ![Empty light](docs/screenshots/empty-light.png) | ![Empty dark](docs/screenshots/empty-dark.png) |

### `folderpicker`
Asynchronous local folder and file browser modal with search, breadcrumbs, list/grid views, hidden-item toggle, and new-folder creation.

| Light | Dark |
|---|---|
| ![FolderPicker light](docs/screenshots/folderpicker-light.png) | ![FolderPicker dark](docs/screenshots/folderpicker-dark.png) |

### Additional Packages
- **`tokens`** — shared corner radius scale, stroke widths, and text sizes.
- **`colorutil`** — RGB/NRGBA helpers, blending, and selection tinting.
- **`strings`** — pluggable localization (`SetLocalizer`) with English fallbacks.
- **`separator`** — hairline horizontal separator.
- **`split`** — hidden-divider wrapper preserving native `container.Split` resizing.
- **`tooltip`** — nonblocking `InformationalPopup`, delayed `HoverTooltip`, and `TooltipLayer`.
- **`menu`** — `ActionMenu`, `FloatingActionMenu`, `DropdownMenu`, `MenuBar`, and `DismissiblePopup`.
- **`dialog`** — `Confirmation`, `ShowInformation`, and `NewEntryForm`.
- **`folderpicker`** — asynchronous local folder and file browser modal with search, breadcrumbs, list/grid views, hidden-item toggle, and new-folder creation.
- **`shortcuts`** — platform-formatted `Label` and tabbed `NewReferenceModal`.
- **`themecard`** — selectable theme card with split light/dark preview.

## Customization

### Register a Custom Color Theme

```go
theme.RegisterColorTheme(theme.ColorTheme{
	ID:   "midnight",
	Name: "Midnight",
	Dark: theme.PaletteSeed{
		Dark:         true,
		Background:   0x0b0e14,
		PrimaryPanel: 0x111622,
		Panel:        0x161c2c,
		Control:      0x1d2538,
		Border:       0x2b3650,
		Separator:    0x33405f,
		Foreground:   0xe6edf7,
		Secondary:    0x8b9ab5,
		Accent:       0x4f9cf9,
		OnAccent:     0x0b0e14,
	},
	Light: theme.PaletteSeed{ /* ... */ },
})
```

### Register a Custom Skin

Use `theme.RegisterSkin` to customize corner radii, size overrides, needle color, and dark-chrome text colors without forking `toneui`:

```go
theme.RegisterSkin(theme.Skin{
	ID:     "square",
	Radius: func(flat float32) float32 { return min(flat, 2) },
})
```

Component-level visual layers can be added via decorator registries such as `button.RegisterDecorator`.

### Localization

Built-in labels and validation messages default to English. Plug in any translator via:

```go
uistrings.SetLocalizer(func(key string, data ...map[string]any) string {
	return myTranslator(key, data...)
})
```

## Regenerating Screenshots

```bash
go run ./cmd/screenshots
```

## Architecture & Contributing

See [AGENTS.md](AGENTS.md) for the 4-layer package architecture, dependency rules, and checklist for adding new components.

## License

Apache License 2.0 — see [LICENSE](LICENSE) and [NOTICE](NOTICE).
