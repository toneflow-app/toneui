# toneui Example Apps

Standalone, runnable mini-applications demonstrating how to compose `toneui` components into real desktop interfaces. All examples support live **Light / Dark** switching via `toggle.ThemeSwitch`.

Run any example from the repository root:

```bash
go run ./examples/<name>
```

---

## `tasks` — Task Manager

```bash
go run ./examples/tasks
```

Demonstrates: `header.ActionHeader`, `badge` (counters and priority pills), `segmented.Control`, `progress.Progress`, `surface.RowSurface`, `toggle.Check`, `empty.State`, `dialog.NewEntryForm`, `dialog.NewConfirm`, and `toggle.ThemeSwitch`.

| Light | Dark |
|---|---|
| ![Tasks light](../docs/screenshots/example-tasks-light.png) | ![Tasks dark](../docs/screenshots/example-tasks-dark.png) |

---

## `pomodoro` — Focus Timer

```bash
go run ./examples/pomodoro
```

Demonstrates: `progress.Ring`, `segmented.Control`, `badge.Badge`, `surface.CompactWorkspacePanel`, `modal.NewWindow` with `input.NumberStepper` duration controls, `button.Button`, and `toggle.ThemeSwitch`.

| Light | Dark |
|---|---|
| ![Pomodoro light](../docs/screenshots/example-pomodoro-light.png) | ![Pomodoro dark](../docs/screenshots/example-pomodoro-dark.png) |

---

## `notes` — Note-Taking App

```bash
go run ./examples/notes
```

Demonstrates: `split.WithHiddenDivider`, `surface.NavigationRow`, `input.Entry` (search and title), `input.NewMultiLineEntry`, `badge.Badge` (live word count), `empty.State`, `dialog.NewConfirm`, `folderpicker.New` (export to folder), and `toggle.ThemeSwitch`.

| Light | Dark |
|---|---|
| ![Notes light](../docs/screenshots/example-notes-light.png) | ![Notes dark](../docs/screenshots/example-notes-dark.png) |

---

## `converter` — Batch Image Converter

```bash
go run ./examples/converter
```

Demonstrates: `header.ActionHeader`, `surface.RowSurface`, `badge` (queue status pills & counter), `folderpicker.NewFilePicker` (`ImageFiles()`), `tile.Tile` format presets, `segmented.Control`, `progress.Progress`, `terminal.Surface` log output, `empty.State`, and `toggle.ThemeSwitch`.

| Light | Dark |
|---|---|
| ![Converter light](../docs/screenshots/example-converter-light.png) | ![Converter dark](../docs/screenshots/example-converter-dark.png) |

---

## `gallery` — Component & Theme Gallery

```bash
go run ./examples/gallery
```

Interactive showcase of every component (including `badge`, `empty`, and `folderpicker`) alongside all 9 built-in flat color themes.

---

## Regenerating Example Screenshots

```bash
go run ./cmd/example-screenshots
```
