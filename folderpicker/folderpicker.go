// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package folderpicker provides an asynchronous, themed local folder and file
// browser modal with search, breadcrumbs, list/grid views, hidden-item toggle,
// and new-folder creation.
package folderpicker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	stdstrings "strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/header"
	"github.com/toneflow-app/toneui/input"
	"github.com/toneflow-app/toneui/menu"
	"github.com/toneflow-app/toneui/modal"
	"github.com/toneflow-app/toneui/separator"
	uistrings "github.com/toneflow-app/toneui/strings"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/tokens"
)

// Place describes a quick-access shortcut in the picker sidebar.
type Place struct {
	Name string
	Path string
	Icon fyne.Resource
}

// Options customizes sidebar places and folder icon artwork.
type Options struct {
	FolderIcon fyne.Resource
	Places     func(home string) []Place
}

// FileKind describes the file extensions and labels for file-selection mode.
type FileKind struct {
	Extensions []string
	Title      string
	Icon       fyne.Resource
	Confirm    string
	Prompt     string
	Search     string
	Empty      string
	Missing    string
}

func (k FileKind) matches(name string) bool {
	ext := stdstrings.ToLower(filepath.Ext(name))
	return ext != "" && slices.Contains(k.Extensions, ext)
}

// ImageFiles returns a FileKind matching PNG and JPEG images.
func ImageFiles() FileKind {
	return FileKind{
		Extensions: []string{".png", ".jpg", ".jpeg"},
		Title:      uistrings.L("Choose Image"),
		Icon:       ftheme.FileImageIcon(),
		Confirm:    uistrings.L("Choose"),
		Prompt:     uistrings.L("Select a PNG or JPEG image."),
		Search:     uistrings.L("Search folders and images…"),
		Empty:      uistrings.L("No folders or images found."),
		Missing:    uistrings.L("The selected image is no longer available"),
	}
}

type entry struct {
	name     string
	path     string
	size     int64
	modified time.Time
	parent   bool
	hidden   bool
	file     bool
}

// Picker browses local folders or selects a supported file inside a modal.
type Picker struct {
	parent                         fyne.Window
	done                           chan struct{}
	popup, child                   *widget.PopUp
	actionMenu                     *menu.ActionMenu
	callback                       func(fyne.ListableURI, error)
	fileCallback                   func(fyne.URI, error)
	load                           func(string) ([]entry, error)
	post                           func(func())
	opts                           Options
	initial, directory, selected   string
	entries                        []entry
	rows                           []*folderRow
	generation                     uint64
	closed, busy, grid, hidden     bool
	fileMode                       bool
	kind                           FileKind
	search                         *input.Entry
	breadcrumbs, places, files     *fyne.Container
	scroll                         *container.Scroll
	trail                          *container.Scroll
	columns                        fyne.CanvasObject
	message, destination           *widget.Label
	confirm, create, view, options *button.Button
}

// New creates a folder picker modal.
func New(parent fyne.Window, directory string, selected func(fyne.ListableURI, error), opts ...Options) *Picker {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return newPicker(parent, directory, false, FileKind{}, selected, nil, o)
}

// NewFilePicker creates a file picker modal filtered by kind.
func NewFilePicker(parent fyne.Window, directory string, kind FileKind, selected func(fyne.URI, error), opts ...Options) *Picker {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	return newPicker(parent, directory, true, kind, nil, selected, o)
}

func newPicker(parent fyne.Window, directory string, fileMode bool, kind FileKind, selected func(fyne.ListableURI, error), fileSelected func(fyne.URI, error), opts Options) *Picker {
	if opts.FolderIcon == nil {
		opts.FolderIcon = ftheme.FolderIcon()
	}
	if opts.Places == nil {
		opts.Places = defaultPlaces
	}
	load := func(path string) ([]entry, error) {
		if fileMode {
			return readItems(path, kind)
		}
		return readItems(path, FileKind{})
	}
	p := &Picker{
		parent:       parent,
		done:         make(chan struct{}),
		callback:     selected,
		fileCallback: fileSelected,
		load:         load,
		post:         fyne.Do,
		opts:         opts,
		initial:      startingDirectory(directory),
		fileMode:     fileMode,
		kind:         kind,
		breadcrumbs:  container.NewHBox(),
		places:       container.NewVBox(),
		files:        container.NewVBox(),
		message:      widget.NewLabel(""),
		destination:  widget.NewLabel(""),
	}
	p.search = input.NewEntry()
	searchPlaceholder := uistrings.L("Search folders…")
	if fileMode {
		searchPlaceholder = kind.Search
	}
	p.search.Entry.SetPlaceHolder(searchPlaceholder)
	p.search.ActionItem = container.New(layout.NewCustomPaddedLayout(0, 0, 0, 8), widget.NewIcon(ftheme.SearchIcon()))
	p.search.OnChanged = func(string) { p.renderFiles() }
	p.message.Wrapping = fyne.TextWrapWord
	p.message.Importance = widget.LowImportance
	p.destination.Truncation = fyne.TextTruncateEllipsis
	p.destination.Importance = widget.LowImportance
	confirmText, confirmIcon := uistrings.L("Select folder"), ftheme.ConfirmIcon()
	modalTitle, modalIcon := uistrings.L("Choose destination folder"), ftheme.FolderOpenIcon()
	if fileMode {
		confirmText, confirmIcon = kind.Confirm, ftheme.DownloadIcon()
		modalTitle, modalIcon = kind.Title, kind.Icon
	}
	p.confirm = button.NewWithIcon(confirmText, confirmIcon, p.accept)
	p.confirm.Importance = widget.HighImportance
	p.confirm.Disable()
	p.create = button.NewWithIcon(uistrings.L("New folder"), ftheme.FolderNewIcon(), p.newFolder)
	p.create.Disable()
	if fileMode {
		p.create.Hide()
		p.destination.SetText(kind.Prompt)
	}
	p.view = button.NewWithIcon("", ftheme.GridIcon(), p.toggleView)
	optionsBtn := button.NewWithIcon("", ftheme.SettingsIcon(), nil)
	optionsBtn.OnTapped = func() { p.showOptions(optionsBtn) }
	p.options = optionsBtn
	search := container.NewGridWrap(fyne.NewSize(220, p.search.MinSize().Height), p.search)
	trail := container.NewHScroll(p.breadcrumbs)
	p.trail = trail
	trail.SetMinSize(fyne.NewSize(120, max(40, p.search.MinSize().Height)))
	navigation := container.NewBorder(nil, nil, nil, search, trail)
	p.columns = container.New(folderColumns{}, widget.NewLabel(uistrings.L("Name")), widget.NewLabel(uistrings.L("Size")), widget.NewLabel(uistrings.L("Modified")))
	p.scroll = container.NewVScroll(p.files)
	table := surface.WorkspacePanel(p.columns, p.scroll)
	listing := container.NewBorder(navigation, p.message, nil, nil, table)
	sidebar := container.NewBorder(nil, nil, nil, header.VerticalSeparator(), container.NewVScroll(p.places))
	body := container.NewBorder(nil, nil, sidebar, nil, container.New(layout.NewCustomPaddedLayout(0, 0, 16, 0), listing))
	cancel := button.NewWithIcon(uistrings.L("Cancel"), ftheme.CancelIcon(), p.Dismiss)
	footer := container.NewBorder(nil, p.destination, nil, nil, modal.Actions(p.create, cancel, p.confirm))
	p.popup = modal.NewWindow(modalTitle, modalIcon, body, footer, p.Dismiss, parent, p.view, optionsBtn)
	p.renderPlaces()
	p.resizeToParent()
	return p
}

func defaultPlaces(home string) []Place {
	return []Place{
		{Name: uistrings.L("Desktop"), Path: filepath.Join(home, "Desktop"), Icon: ftheme.DesktopIcon()},
		{Name: uistrings.L("Documents"), Path: filepath.Join(home, "Documents"), Icon: ftheme.DocumentIcon()},
		{Name: uistrings.L("Downloads"), Path: filepath.Join(home, "Downloads"), Icon: ftheme.DownloadIcon()},
		{Name: uistrings.L("Music"), Path: filepath.Join(home, "Music"), Icon: ftheme.MediaMusicIcon()},
		{Name: uistrings.L("Pictures"), Path: filepath.Join(home, "Pictures"), Icon: ftheme.FileImageIcon()},
		{Name: uistrings.L("Videos"), Path: filepath.Join(home, "Videos"), Icon: ftheme.MediaVideoIcon()},
	}
}

func (p *Picker) Show() {
	if p.closed {
		return
	}
	p.popup.Show()
	p.navigate(p.initial)
}

func (p *Picker) Resize(size fyne.Size) { p.popup.Resize(size) }
func (p *Picker) Dismiss()              { p.finish(nil, nil) }

func (p *Picker) resizeToParent() {
	sz := p.parent.Canvas().Size()
	p.Resize(fyne.NewSize(min(1200, sz.Width-48), min(720, sz.Height-48)))
}

func (p *Picker) showError(err error) {
	p.message.Importance = widget.DangerImportance
	input.SetErrorLabel(p.message, err)
}

func (p *Picker) finish(location fyne.ListableURI, err error) {
	if !p.close() {
		return
	}
	if p.callback != nil {
		p.callback(location, err)
	}
	if p.fileCallback != nil {
		p.fileCallback(location, err)
	}
}

func (p *Picker) finishFile(location fyne.URI, err error) {
	if !p.close() {
		return
	}
	if p.fileCallback != nil {
		p.fileCallback(location, err)
	}
}

func (p *Picker) close() bool {
	if p.closed {
		return false
	}
	p.closed = true
	close(p.done)
	p.generation++
	if p.child != nil {
		p.child.Hide()
	}
	if p.actionMenu != nil {
		p.actionMenu.Hide()
	}
	p.popup.Hide()
	return true
}

func (p *Picker) accept() {
	if p.busy || p.closed {
		return
	}
	if p.fileMode {
		var selected *entry
		for i := range p.entries {
			if p.entries[i].path == p.selected && p.entries[i].file {
				selected = &p.entries[i]
				break
			}
		}
		if selected == nil {
			return
		}
		info, err := os.Stat(selected.path)
		if err != nil {
			p.showError(err)
			return
		}
		if !info.Mode().IsRegular() {
			p.showError(errors.New(p.kind.Missing))
			return
		}
		p.finishFile(storage.NewFileURI(selected.path), nil)
		return
	}
	dir := p.directory
	if p.selected != "" {
		dir = p.selected
	}
	info, err := os.Stat(dir)
	if err != nil {
		p.showError(err)
		return
	}
	if !info.IsDir() {
		p.showError(errors.New(uistrings.L("The selected folder is no longer available")))
		return
	}
	loc, err := storage.ListerForURI(storage.NewFileURI(dir))
	if err != nil {
		p.showError(err)
		return
	}
	p.finish(loc, nil)
}

func (p *Picker) navigate(directory string) {
	if p.closed {
		return
	}
	p.generation++
	gen := p.generation
	directory = filepath.Clean(directory)
	p.busy = true
	for _, row := range p.rows {
		row.Disable()
	}
	p.confirm.Disable()
	p.create.Disable()
	p.message.Importance = widget.LowImportance
	p.message.SetText(uistrings.L("Loading folders…"))
	load := p.load
	go func() {
		items, err := load(directory)
		select {
		case <-p.done:
			return
		default:
		}
		p.post(func() {
			if p.closed || gen != p.generation {
				return
			}
			if err != nil {
				p.busy = false
				for _, row := range p.rows {
					row.Enable()
				}
				p.showError(err)
				if p.directory != "" {
					if p.fileMode {
						p.confirm.Disable()
					} else {
						p.confirm.Enable()
						p.create.Enable()
					}
				}
				return
			}
			p.directory = directory
			p.selected = ""
			p.entries = items
			p.search.SetText("")
			if p.fileMode {
				p.confirm.Disable()
				p.destination.SetText(p.kind.Prompt)
			} else {
				p.confirm.Enable()
				p.create.Enable()
				p.destination.SetText(directory)
			}
			p.message.SetText("")
			p.renderBreadcrumbs()
			p.renderPlaces()
			p.renderFiles()
			p.scroll.ScrollToTop()
			p.busy = false
			p.renderFiles()
		})
	}()
}

func (p *Picker) toggleView() {
	p.grid = !p.grid
	if p.grid {
		p.view.SetIcon(ftheme.ListIcon())
		p.columns.Hide()
	} else {
		p.view.SetIcon(ftheme.GridIcon())
		p.columns.Show()
	}
	p.renderFiles()
}

func (p *Picker) selectFolder(path string) {
	if p.busy || p.closed {
		return
	}
	p.selected = path
	selectedFile := false
	for _, e := range p.entries {
		if e.path == path && e.file {
			selectedFile = true
			break
		}
	}
	if p.fileMode && !selectedFile {
		p.destination.SetText(p.kind.Prompt)
		p.confirm.Disable()
	} else {
		p.destination.SetText(path)
		if !p.fileMode || selectedFile {
			p.confirm.Enable()
		}
	}
	for _, row := range p.rows {
		row.selected = row.entry.path == path
		row.Refresh()
	}
}

func (p *Picker) handleRowKey(index int, event *fyne.KeyEvent) bool {
	if p.busy || p.closed || index < 0 || index >= len(p.rows) {
		return true
	}
	switch event.Name {
	case fyne.KeyReturn, fyne.KeyRight:
		if p.rows[index].entry.file {
			p.selectFolder(p.rows[index].entry.path)
			p.accept()
		} else {
			p.navigate(p.rows[index].entry.path)
		}
	case fyne.KeyBackspace, fyne.KeyLeft:
		p.navigate(filepath.Dir(p.directory))
	case fyne.KeyUp, fyne.KeyDown:
		off := 1
		if event.Name == fyne.KeyUp {
			off = -1
		}
		index = max(0, min(len(p.rows)-1, index+off))
		p.selectFolder(p.rows[index].entry.path)
		p.parent.Canvas().Focus(p.rows[index])
		row := p.rows[index]
		if row.Position().Y < p.scroll.Offset.Y {
			p.scroll.Offset.Y = row.Position().Y
		}
		if b := row.Position().Y + row.Size().Height; b > p.scroll.Offset.Y+p.scroll.Size().Height {
			p.scroll.Offset.Y = b - p.scroll.Size().Height
		}
		p.scroll.Refresh()
	default:
		return false
	}
	return true
}

func (p *Picker) newFolder() {
	if p.busy || p.closed || p.child != nil {
		return
	}
	name := input.NewEntry()
	name.Entry.SetPlaceHolder(uistrings.L("Folder name"))
	errLbl := widget.NewLabel("")
	errLbl.Importance = widget.DangerImportance
	errLbl.Wrapping = fyne.TextWrapWord
	creating := false
	dismiss := func() {
		if !creating {
			p.child.Hide()
			p.child = nil
		}
	}
	create := button.NewWithIcon(uistrings.L("Create"), ftheme.FolderNewIcon(), nil)
	create.Importance = widget.HighImportance
	create.Disable()
	name.OnChanged = func(v string) {
		if validateFolderName(stdstrings.TrimSpace(v)) == nil {
			create.Enable()
		} else {
			create.Disable()
		}
	}
	create.OnTapped = func() {
		val := stdstrings.TrimSpace(name.Text)
		if creating || validateFolderName(val) != nil {
			return
		}
		creating = true
		create.Disable()
		name.Disable()
		path := filepath.Join(p.directory, val)
		go func() {
			err := os.Mkdir(path, 0755)
			select {
			case <-p.done:
				return
			default:
			}
			p.post(func() {
				creating = false
				if p.closed {
					return
				}
				if err != nil {
					input.SetErrorLabel(errLbl, fmt.Errorf("%s: %w", uistrings.L("Could not create folder"), err))
					name.Enable()
					create.Enable()
					return
				}
				dismiss()
				p.navigate(path)
			})
		}()
	}
	actions := modal.Actions(nil, button.New(uistrings.L("Cancel"), dismiss), create)
	p.child = modal.NewWindow(uistrings.L("New folder"), ftheme.FolderNewIcon(), container.NewVBox(name, errLbl), actions, dismiss, p.parent)
	p.child.Resize(fyne.NewSize(480, 240))
	p.child.Show()
	p.parent.Canvas().Focus(name)
}

func (p *Picker) renderFiles() {
	focusedPath := ""
	for _, row := range p.rows {
		if p.parent.Canvas().Focused() == row {
			focusedPath = row.entry.path
			break
		}
	}
	query := stdstrings.ToLower(stdstrings.TrimSpace(p.search.Text))
	entries := []entry{}
	if p.directory != "" && query == "" {
		parent := filepath.Dir(p.directory)
		if parent != p.directory {
			entries = append(entries, entry{name: "..", path: parent, parent: true})
		}
	}
	for _, e := range p.entries {
		if !p.hidden && e.hidden {
			continue
		}
		if !stdstrings.Contains(stdstrings.ToLower(e.name), query) {
			continue
		}
		entries = append(entries, e)
	}
	p.rows = nil
	objs := make([]fyne.CanvasObject, 0, len(entries))
	for i, e := range entries {
		e := e
		idx := i
		row := newFolderRow(e, p.grid, p.opts.FolderIcon, func() { p.selectFolder(e.path) }, func() {
			if e.file {
				p.selectFolder(e.path)
				p.accept()
			} else {
				p.navigate(e.path)
			}
		})
		row.selected = e.path == p.selected
		row.alternate = i%2 == 1
		row.Refresh()
		row.OnKey = func(ev *fyne.KeyEvent) bool { return p.handleRowKey(idx, ev) }
		p.rows = append(p.rows, row)
		objs = append(objs, row)
	}
	p.files.Objects = objs
	if p.grid {
		p.view.Importance = widget.HighImportance
		p.files.Layout = container.NewGridWrap(fyne.NewSize(150, 112)).Layout
	} else {
		p.view.Importance = widget.MediumImportance
		p.files.Layout = layout.NewVBoxLayout()
	}
	p.view.Refresh()
	p.files.Refresh()
	if focusedPath != "" {
		p.parent.Canvas().Unfocus()
		for _, row := range p.rows {
			if row.entry.path == focusedPath {
				p.parent.Canvas().Focus(row)
				break
			}
		}
	}
	if !p.busy && p.message.Importance != widget.DangerImportance {
		if len(entries) == 0 {
			if p.fileMode {
				p.message.SetText(p.kind.Empty)
			} else {
				p.message.SetText(uistrings.L("No folders found."))
			}
		} else {
			p.message.SetText("")
		}
	}
	visible := p.selected == ""
	for _, e := range entries {
		visible = visible || e.path == p.selected
	}
	if !visible {
		p.selected = ""
		if p.fileMode {
			p.destination.SetText(p.kind.Prompt)
			p.confirm.Disable()
		} else {
			p.destination.SetText(p.directory)
		}
	}
}

func (p *Picker) showOptions(anchor fyne.CanvasObject) {
	label := uistrings.L("Show hidden folders")
	if p.fileMode {
		label = uistrings.L("Show hidden items")
	}
	item := fyne.NewMenuItem(label, func() {
		p.hidden = !p.hidden
		p.renderFiles()
	})
	item.Checked = p.hidden
	if p.hidden {
		item.Icon = ftheme.ConfirmIcon()
	}
	if p.actionMenu != nil {
		p.actionMenu.Hide()
	}
	p.actionMenu = menu.NewActionMenu(fyne.NewMenu("", item), nil, p.parent.Canvas())
	p.actionMenu.ShowAtRelativePosition(fyne.NewPos(0, anchor.Size().Height+4), anchor)
}

func (p *Picker) renderBreadcrumbs() {
	var crumbs []fyne.CanvasObject
	vol := filepath.VolumeName(p.directory)
	root := vol + string(filepath.Separator)
	add := func(name, path string) {
		if len(crumbs) > 0 {
			crumbs = append(crumbs, widget.NewIcon(ftheme.NavigateNextIcon()))
		}
		b := button.New(name, func() { p.navigate(path) })
		if path == p.directory {
			b.Importance = widget.HighImportance
		}
		crumbs = append(crumbs, b)
	}
	add(root, root)
	path := root
	for _, part := range stdstrings.Split(stdstrings.TrimPrefix(p.directory, root), string(filepath.Separator)) {
		if part == "" {
			continue
		}
		path = filepath.Join(path, part)
		lbl := part
		if r := []rune(lbl); len(r) > 22 {
			lbl = string(r[:21]) + "…"
		}
		add(lbl, path)
	}
	p.breadcrumbs.Objects = crumbs
	p.breadcrumbs.Refresh()
	p.trail.Refresh()
	p.trail.ScrollToOffset(fyne.NewPos(max(0, p.breadcrumbs.MinSize().Width-p.trail.Size().Width), 0))
}

func (p *Picker) renderPlaces() {
	home, _ := os.UserHomeDir()
	root := string(filepath.Separator)
	objs := []fyne.CanvasObject{}
	add := func(name, path string, icon fyne.Resource) {
		b := button.NewWithIcon(name, icon, func() { p.navigate(path) })
		b.Alignment = widget.ButtonAlignLeading
		b.Importance = widget.LowImportance
		if path == p.directory {
			b.Importance = widget.HighImportance
		}
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			b.Disable()
		}
		b.Refresh()
		objs = append(objs, container.NewGridWrap(fyne.NewSize(176, 40), b))
	}
	add(uistrings.L("Home"), home, ftheme.HomeIcon())
	add(uistrings.L("Computer"), root, ftheme.ComputerIcon())
	for _, place := range p.opts.Places(home) {
		add(place.Name, place.Path, place.Icon)
	}
	if p.initial != home && p.initial != root {
		objs = append(objs, separator.New())
		add(filepath.Base(p.initial), p.initial, p.opts.FolderIcon)
	}
	p.places.Objects = objs
	p.places.Refresh()
}

func readItems(directory string, kind FileKind) ([]entry, error) {
	dirEntries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	var items []entry
	for _, e := range dirEntries {
		path := filepath.Join(directory, e.Name())
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		isDir := info.IsDir()
		isFile := info.Mode().IsRegular() && kind.matches(e.Name())
		if !isDir && !isFile {
			continue
		}
		items = append(items, entry{
			name:     e.Name(),
			path:     path,
			size:     info.Size(),
			modified: info.ModTime(),
			hidden:   stdstrings.HasPrefix(e.Name(), "."),
			file:     isFile,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		l, r := stdstrings.ToLower(items[i].name), stdstrings.ToLower(items[j].name)
		if l == r {
			return items[i].name < items[j].name
		}
		return l < r
	})
	return items, nil
}

func startingDirectory(requested string) string {
	trimmed := stdstrings.TrimSpace(requested)
	if trimmed != "" {
		if abs, err := filepath.Abs(trimmed); err == nil {
			if info, err := os.Stat(abs); err == nil && info.IsDir() {
				return abs
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	dir, _ := os.Getwd()
	return dir
}

func validateFolderName(name string) error {
	if name == "" || name == "." || name == ".." || stdstrings.ContainsAny(name, `/\`) || stdstrings.ContainsRune(name, 0) {
		return errors.New(uistrings.L("Enter a folder name without path separators"))
	}
	return nil
}

type folderRow struct {
	button.Button
	entry                            entry
	folderIcon                       fyne.Resource
	grid, selected, focused, hovered bool
	alternate                        bool
	open                             func()
}

func newFolderRow(e entry, grid bool, folderIcon fyne.Resource, selectFn, open func()) *folderRow {
	r := &folderRow{entry: e, grid: grid, folderIcon: folderIcon, open: open}
	r.Text = e.name
	r.OnTapped = selectFn
	r.ExtendBaseWidget(r)
	return r
}

func (r *folderRow) Tapped(event *fyne.PointEvent) {
	if r.Disabled() {
		return
	}
	if !r.grid && !r.entry.file && event != nil && event.Position.X >= r.Size().Width-32 {
		r.open()
		return
	}
	r.Button.Tapped(event)
}

func (r *folderRow) DoubleTapped(*fyne.PointEvent) {
	if !r.Disabled() {
		r.open()
	}
}

func (r *folderRow) FocusGained()                { r.focused = true; r.Button.FocusGained() }
func (r *folderRow) FocusLost()                  { r.focused = false; r.Button.FocusLost() }
func (r *folderRow) MouseIn(e *desktop.MouseEvent) { r.hovered = true; r.Button.MouseIn(e) }
func (r *folderRow) MouseOut()                   { r.hovered = false; r.Button.MouseOut() }

func (r *folderRow) CreateRenderer() fyne.WidgetRenderer {
	icon := r.folderIcon
	if r.entry.parent {
		icon = ftheme.NavigateBackIcon()
	} else if r.entry.file {
		icon = ftheme.FileIcon()
	}
	modified := "—"
	if !r.entry.modified.IsZero() {
		modified = r.entry.modified.Format("Jan 02, 2006 15:04")
	}
	name := widget.NewLabel(r.entry.name)
	name.Truncation = fyne.TextTruncateEllipsis
	sz := "—"
	if r.entry.file {
		sz = formatSize(r.entry.size)
	}
	ren := &folderRowRenderer{
		row:      r,
		surface:  surface.NewRow(),
		icon:     widget.NewIcon(icon),
		arrow:    widget.NewIcon(ftheme.NavigateNextIcon()),
		name:     name,
		size:     canvas.NewText(sz, nil),
		modified: canvas.NewText(modified, nil),
	}
	ren.background, ren.selection, ren.focus = ren.surface.Layers()
	ren.Refresh()
	return ren
}

func formatSize(sz int64) string {
	const unit = int64(1024)
	if sz < unit {
		return fmt.Sprintf("%d B", sz)
	}
	v := float64(sz)
	for _, s := range []string{"KB", "MB", "GB", "TB"} {
		v /= float64(unit)
		if v < float64(unit) {
			return fmt.Sprintf("%.1f %s", v, s)
		}
	}
	return fmt.Sprintf("%.1f PB", v/float64(unit))
}

type folderRowRenderer struct {
	row                          *folderRow
	surface                      surface.RowSurface
	background, selection, focus fyne.CanvasObject
	icon, arrow                  *widget.Icon
	name                         *widget.Label
	size, modified               *canvas.Text
}

func (r *folderRowRenderer) Layout(size fyne.Size) {
	r.surface.Layout(size)
	if r.row.grid {
		r.icon.Move(fyne.NewPos((size.Width-32)/2, 18))
		r.icon.Resize(fyne.NewSize(32, 32))
		r.name.Move(fyne.NewPos(6, 62))
		r.name.Resize(fyne.NewSize(max(0, size.Width-12), 36))
		return
	}
	r.icon.Move(fyne.NewPos(12, (size.Height-20)/2))
	r.icon.Resize(fyne.NewSize(20, 20))
	r.name.Move(fyne.NewPos(38, (size.Height-36)/2))
	r.name.Resize(fyne.NewSize(max(0, size.Width-318), 36))
	r.size.Move(fyne.NewPos(size.Width-268, (size.Height-r.size.MinSize().Height)/2))
	r.modified.Move(fyne.NewPos(size.Width-180, (size.Height-r.modified.MinSize().Height)/2))
	r.arrow.Move(fyne.NewPos(size.Width-26, (size.Height-16)/2))
	r.arrow.Resize(fyne.NewSize(16, 16))
}

func (r *folderRowRenderer) MinSize() fyne.Size {
	if r.row.grid {
		return fyne.NewSize(150, 112)
	}
	return fyne.NewSize(420, 44)
}

func (r *folderRowRenderer) Objects() []fyne.CanvasObject {
	if r.row.grid {
		return []fyne.CanvasObject{r.background, r.selection, r.focus, r.icon, r.name}
	}
	objs := []fyne.CanvasObject{r.background, r.selection, r.focus, r.icon, r.name, r.size, r.modified}
	if !r.row.entry.file {
		objs = append(objs, r.arrow)
	}
	return objs
}

func (*folderRowRenderer) Destroy() {}

func (r *folderRowRenderer) Refresh() {
	if !r.row.entry.modified.IsZero() {
		r.modified.Text = r.row.entry.modified.Format("Jan 02, 2006 15:04")
	}
	row := r.row
	r.surface.Apply(surface.RowState{
		Selected:  row.selected,
		Hovered:   row.hovered,
		Focused:   row.focused,
		Disabled:  row.Disabled(),
		Alternate: row.alternate && !row.grid,
	})
	r.name.TextStyle.Bold = row.selected
	r.name.Alignment = fyne.TextAlignLeading
	if row.grid {
		r.name.Alignment = fyne.TextAlignCenter
	}
	r.size.Color = ftheme.Color(ftheme.ColorNamePlaceHolder)
	r.modified.Color = r.size.Color
	r.size.TextSize = tokens.TextSizeCaption
	r.modified.TextSize = tokens.TextSizeCaption
	r.Layout(row.Size())
	for _, obj := range r.Objects() {
		obj.Refresh()
	}
}

type folderColumns struct{}

func (folderColumns) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(420, 36) }

func (folderColumns) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(38, 0))
	objects[0].Resize(fyne.NewSize(max(0, size.Width-318), 36))
	objects[1].Move(fyne.NewPos(size.Width-276, 0))
	objects[1].Resize(fyne.NewSize(84, 36))
	objects[2].Move(fyne.NewPos(size.Width-188, 0))
	objects[2].Resize(fyne.NewSize(180, 36))
}
