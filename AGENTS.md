# AGENTS.md

Architecture and contribution guide for `github.com/toneflow-app/toneui`.

## Overview

`toneui` is a componentized, Apache 2.0 library of reusable [Fyne.io](https://fyne.io) (`v2.8.3`) widgets and built-in flat color themes extracted from Tone Flow.

Key design goals:
- **Zero domain coupling**: no product-specific logic, proprietary themes, or native webviews.
- **Componentized subpackages**: each widget/concern lives in its own focused package (e.g. `button`, `slider`, `tabs`, `modal`).
- **Strictly layered imports**: no circular dependencies.
- **Live theming**: colors, radii, and strokes resolve dynamically from `toneui/theme` and `toneui/tokens` during `Refresh()`, so theme switches restyle mounted widgets live.

## 4-Layer Architecture

Imports must **only** point downward (or stay within the same package).

```text
Layer 3 — Composite Components
  menu/         (ActionMenu, FloatingActionMenu, DropdownMenu, MenuBar, DismissiblePopup)
  parameter/    (Parameter, Jog)
  modal/        (NewWindow, NewContent, Actions, Frame, LoadingOverlay)
  dialog/       (Confirmation, ShowInformation, NewEntryForm)
  folderpicker/ (Picker, FileKind, Place, Options)
  shortcuts/    (Label, NewReferenceModal)
  themecard/    (Card with split light/dark preview)
        │
        ▼
Layer 2 — Atomic Components
  button/      (Button, Help, Close, MacClose, TooltipButton, ChoiceButton)
  badge/       (Badge, NewCount, semantic variants)
  empty/       (State with icon tile, title, message, and action)
  slider/      (Slider)
  jogslider/   (JogSlider)
  segmented/   (Control)
  selectmenu/  (Select — avoids Go reserved keyword 'select')
  progress/    (Progress, Activity, Ring)
  surface/     (Panel, WorkspacePanel, PrimaryWorkspacePanel, FloatingSurface, RowSurface, NavigationRow)
  separator/   (Separator)
  split/       (WithHiddenDivider)
  header/      (ActionHeader, VerticalSeparator)
  tile/        (Tile, ChoiceCard)
  toggle/      (Tile, Check, ThemeSwitch)
  tooltip/     (InformationalPopup, HoverTooltip, TooltipLayer)
  tabs/        (Tabs, NewScrollable, NewSidebar)
  terminal/    (Surface)
  input/       (Entry, ParseNumber, SetErrorLabel, Stepper, NumberStepper)
  window/      (TitleBar, Controls, DragArea, ConstrainedSize, WithMinSize)
        │
        ▼
Layer 1 — Theme, Fonts & Skin Hooks
  theme/       (Theme, ColorTheme, PaletteSeed, RegisterColorTheme, RegisterSkin,
                AppTheme, TypeTheme, DarkChromeTheme, embedded Inter OFL fonts)
        │
        ▼
Layer 0 — Foundations (no internal toneui imports)
  tokens/      (Radius*, Stroke*, TextSize*, PillRadius, SetRadiusFunc)
  colorutil/   (Color, RGB, Translucent, MixRGB, SelectionTint)
  strings/     (L, SetLocalizer — pluggable i18n with English fallback)
```

### Allowed exceptions within Layer 2
- `button` imports `tooltip` (for `TooltipButton` and `ChoiceButton`).
- `tabs` imports `button` and `surface`.
- `input` imports `button`.
- `header` stays standalone (does not import `separator`).
- `selectmenu` uses a callback (`SetMenuPresenter`) instead of importing `menu`, avoiding a Layer 2 → Layer 3 cycle.

## Conventions

1. **License header**: every `.go` file starts with:
   ```go
   // Copyright 2026 Ruan Felisbino (https://ruan.sh)
   // SPDX-License-Identifier: Apache-2.0
   ```
2. **Design tokens over magic numbers**:
   - Read corner radii via `tokens.RadiusSmall()`, `tokens.RadiusControl()`, `tokens.RadiusCard()`, `tokens.RadiusSurface()`, `tokens.RadiusCheckbox()`, or `tokens.PillRadius(size)` inside `Refresh()`. Never hardcode radii, because custom skins can override the radius scale via `theme.RegisterSkin`.
   - Use `tokens.StrokeFine`, `tokens.StrokeHairline`, `tokens.StrokeEmphasis`.
   - Never hardcode interface colors in components; resolve through `fyne.io/fyne/v2/theme` or `toneui/theme` color names.
3. **Avoid Go reserved keywords as package names**: use descriptive names like `selectmenu` instead of `select`.
4. **Localization**: route any user-visible generic string (e.g. `"Close"`, `"Cancel"`, validation errors) through `github.com/toneflow-app/toneui/strings.L(...)`. Do not import external i18n libraries.
5. **Extensible skins**: keep built-in rendering 100% flat. If an external app needs extra visual layers (e.g. gradients or accent bars), expose a minimal `Decorator` / `RegisterDecorator` interface keyed by `theme.SkinID`.
6. **Public API style**: keep constructors short and idiomatic to the package name (`button.New`, `slider.New`, `tabs.New`, `segmented.New`, `progress.New`).

## How to Add a New Component

1. **Choose the right layer**:
   - Pure widget depending only on Fyne + `tokens`/`theme`/`strings` → Layer 2.
   - Widget composing other Layer 2 widgets → Layer 3.
2. **Create the package directory**: e.g. `mywidget/mywidget.go` (and `mywidget/mywidget_test.go`).
3. **Implement live theming**:
   - Extend `widget.BaseWidget` (or `widget.DisableableWidget`).
   - Re-read colors and `tokens.Radius*()` in `Refresh()`.
   - Provide distinct normal, hover, focused, selected, and disabled states where applicable.
   - Return `desktop.PointerCursor` when interactive and enabled, `desktop.DefaultCursor` when disabled.
4. **Add tests**: cover states, interactions, and theme switching using `fyne.io/fyne/v2/test`.
5. **Add to gallery and screenshots**:
   - Add an interactive sample to `examples/gallery/main.go`.
   - Add a `shot` entry to `cmd/screenshots/main.go`.
   - Regenerate screenshots (`go run ./cmd/screenshots`) and inspect both `*-light.png` and `*-dark.png`.
   - Document the new package in `README.md`.

## Common Commands

```bash
# Run vet, tests, and build all packages
go vet ./...
go test ./...
go build ./...

# Run the interactive gallery
go run ./examples/gallery

# Regenerate light & dark component screenshots
go run ./cmd/screenshots
```
