// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package tabs provides horizontal and sidebar tab navigation with preserved
// page state, disabled-tab guards, and keyboard navigation.
package tabs

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// Item describes a named page in Tabs.
type Item struct {
	Text    string
	Icon    fyne.Resource
	Content fyne.CanvasObject
}

// NewItem creates a tab Item.
func NewItem(text string, content fyne.CanvasObject) *Item {
	return &Item{Text: text, Content: content}
}

// Tabs is a themed tab strip with pointer cursors and keyboard navigation.
type Tabs struct {
	widget.BaseWidget
	items       []*Item
	pages       []fyne.CanvasObject
	scrolls     []*container.Scroll
	buttons     []*button.Button
	sidebarRows []*surface.NavigationRow
	sidebarPage *container.Scroll
	themes      []*tabButtonTheme
	surfaces    []*tabSurface
	divider     *tabDivider
	body        *fyne.Container
	content     fyne.CanvasObject
	selected    int
	OnSelected  func(*Item)
}

// New creates horizontal tabs.
func New(items ...*Item) *Tabs { return newTabs(false, false, items...) }

// NewScrollable creates horizontal tabs whose pages scroll independently.
func NewScrollable(items ...*Item) *Tabs { return newTabs(false, true, items...) }

// NewSidebar creates vertical sidebar navigation tabs.
func NewSidebar(items ...*Item) *Tabs { return newTabs(true, false, items...) }

func newTabs(sidebar, scrollPages bool, items ...*Item) *Tabs {
	cur := &Tabs{
		items:    append([]*Item(nil), items...),
		selected: -1,
		body:     container.NewStack(),
	}
	cur.ExtendBaseWidget(cur)
	row := container.NewHBox()
	if sidebar {
		row = container.NewVBox()
	}

	for index, item := range cur.items {
		if sidebar {
			itemRow := surface.NewNavigationRow(item.Icon, "", item.Text, func() { cur.SelectIndex(index) })
			itemRow.OnKey = func(event *fyne.KeyEvent) bool { return cur.navigate(event, index, itemRow) }
			cur.sidebarRows = append(cur.sidebarRows, itemRow)
			cur.pages = append(cur.pages, item.Content)
			row.Add(itemRow)
			continue
		}
		btn := button.NewWithIcon(item.Text, tabIcon(item.Icon), func() { cur.SelectIndex(index) })
		btn.SetControlOutline(false)
		appearance := &tabButtonTheme{horizontal: !sidebar}
		btn.OnKey = func(event *fyne.KeyEvent) bool { return cur.navigate(event, index, btn) }
		cur.buttons = append(cur.buttons, btn)
		cur.themes = append(cur.themes, appearance)
		surf := newTabSurface()
		cur.surfaces = append(cur.surfaces, surf)
		page := item.Content
		if scrollPages {
			scroll := container.NewVScroll(page)
			cur.scrolls = append(cur.scrolls, scroll)
			page = scroll
		}
		cur.pages = append(cur.pages, page)
		row.Add(container.NewStack(surf, container.NewThemeOverride(btn, appearance)))
	}

	cur.divider = newTabDivider()
	hdr := container.New(tabHeaderLayout{}, row, cur.divider)
	page := container.New(layout.NewCustomPaddedLayout(8, 0, 0, 0), cur.body)
	cur.content = container.NewBorder(hdr, nil, nil, nil, page)
	if sidebar {
		insetRows := container.New(layout.NewCustomPaddedLayout(10, 0, 0, 0), row)
		nav := surface.NavigationSidebar(196, nil, insetRows)
		cur.sidebarPage = container.NewScroll(cur.body)
		page = container.New(layout.NewCustomPaddedLayout(0, 0, 18, 0), cur.sidebarPage)
		cur.content = container.NewBorder(nil, nil, nav, nil, page)
	}
	cur.SelectIndex(0)
	return cur
}

func (cur *Tabs) SetEnabled(enabled bool) {
	for i := range cur.items {
		cur.SetDisabled(i, !enabled)
	}
}

func (cur *Tabs) SetContent(index int, content fyne.CanvasObject) {
	if index < 0 || index >= len(cur.items) {
		return
	}
	cur.items[index].Content = content
	if len(cur.scrolls) > 0 {
		scroll := cur.scrolls[index]
		offset := scroll.Offset
		scroll.Content = content
		scroll.Refresh()
		scroll.Offset = fyne.NewPos(0, min(offset.Y, max(float32(0), content.MinSize().Height-scroll.Size().Height)))
	} else {
		cur.pages[index] = content
	}
	if index == cur.selected && len(cur.scrolls) == 0 {
		cur.body.Objects = []fyne.CanvasObject{cur.pages[index]}
		cur.body.Refresh()
	}
}

func (cur *Tabs) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(cur.content)
}

type tabControl interface {
	fyne.CanvasObject
	fyne.Focusable
	fyne.Disableable
}

func (cur *Tabs) control(index int) tabControl {
	if cur.sidebarRows != nil {
		return cur.sidebarRows[index]
	}
	return cur.buttons[index]
}

func (cur *Tabs) navigate(event *fyne.KeyEvent, index int, ctrl tabControl) bool {
	if ctrl.Disabled() {
		return true
	}
	target := index
	switch event.Name {
	case fyne.KeyLeft, fyne.KeyUp:
		if event.Name == fyne.KeyUp && cur.sidebarRows == nil {
			return false
		}
		target--
	case fyne.KeyRight, fyne.KeyDown:
		if event.Name == fyne.KeyDown && cur.sidebarRows == nil {
			return false
		}
		target++
	case fyne.KeyHome:
		target = 0
	case fyne.KeyEnd:
		target = len(cur.items) - 1
	default:
		return false
	}
	cur.SelectIndex(max(0, min(target, len(cur.items)-1)))
	if c := fyne.CurrentApp().Driver().CanvasForObject(ctrl); c != nil && cur.selected >= 0 {
		c.Focus(cur.control(cur.selected))
	}
	return true
}

func (cur *Tabs) SetDisabled(index int, disabled bool) {
	if index < 0 || index >= len(cur.items) {
		return
	}
	ctrl := cur.control(index)
	if disabled {
		ctrl.Disable()
	} else {
		ctrl.Enable()
	}
}

func (cur *Tabs) SelectedIndex() int { return cur.selected }

func (cur *Tabs) SelectIndex(index int) {
	if index < 0 || index >= len(cur.items) || index == cur.selected || cur.control(index).Disabled() {
		return
	}
	cur.selected = index
	for i, row := range cur.sidebarRows {
		row.SetSelected(i == index)
	}
	for i, btn := range cur.buttons {
		cur.themes[i].selected = i == index
		btn.Refresh()
		if cur.surfaces[i] != nil {
			cur.surfaces[i].setSelected(i == index)
		}
	}
	cur.body.Objects = []fyne.CanvasObject{cur.pages[index]}
	cur.body.Refresh()
	if cur.sidebarPage != nil {
		cur.sidebarPage.ScrollToOffset(fyne.NewPos(0, 0))
		cur.sidebarPage.Refresh()
	}
	if cur.OnSelected != nil {
		cur.OnSelected(cur.items[index])
	}
}

func tabIcon(icon fyne.Resource) fyne.Resource {
	if icon == nil {
		return nil
	}
	return ftheme.NewColoredResource(icon, theme.TabIconForeground)
}

type tabButtonTheme struct {
	theme.AppTheme
	selected   bool
	horizontal bool
}

func (cur *tabButtonTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.TabIconForeground {
		return cur.AppTheme.Color(ftheme.ColorNameForeground, variant)
	}
	if name == ftheme.ColorNameButton && (cur.horizontal || !cur.selected) {
		return color.Transparent
	}
	if cur.selected {
		switch name {
		case ftheme.ColorNameButton:
			return cur.AppTheme.Color(ftheme.ColorNameSelection, variant)
		case ftheme.ColorNameForeground:
			return cur.AppTheme.Color(ftheme.ColorNamePrimary, variant)
		}
	} else if name == ftheme.ColorNameButton {
		return color.Transparent
	}
	return cur.AppTheme.Color(name, variant)
}

type tabSurface struct {
	widget.BaseWidget
	background *canvas.Rectangle
	bottomFill *canvas.Rectangle
	selected   bool
}

func newTabSurface() *tabSurface {
	s := &tabSurface{
		background: canvas.NewRectangle(color.Transparent),
		bottomFill: canvas.NewRectangle(color.Transparent),
	}
	s.background.TopLeftCornerRadius = tokens.RadiusControl()
	s.background.TopRightCornerRadius = tokens.RadiusControl()
	s.ExtendBaseWidget(s)
	return s
}

func (s *tabSurface) setSelected(selected bool) {
	s.selected = selected
	s.Refresh()
}

func (s *tabSurface) CreateRenderer() fyne.WidgetRenderer { return &tabSurfaceRenderer{surface: s} }

type tabSurfaceRenderer struct{ surface *tabSurface }

func (r *tabSurfaceRenderer) Layout(size fyne.Size) {
	r.surface.background.Resize(size)
	bh := min(float32(2), size.Height)
	r.surface.bottomFill.Move(fyne.NewPos(0, max(0, size.Height-bh)))
	r.surface.bottomFill.Resize(fyne.NewSize(size.Width, bh))
}

func (*tabSurfaceRenderer) MinSize() fyne.Size { return fyne.Size{} }

func (r *tabSurfaceRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.surface.background, r.surface.bottomFill}
}

func (*tabSurfaceRenderer) Destroy() {}

func (r *tabSurfaceRenderer) Refresh() {
	bg := r.surface.background
	rad := tokens.RadiusControl()
	bg.TopLeftCornerRadius, bg.TopRightCornerRadius = rad, rad
	if r.surface.selected {
		bg.FillColor = ftheme.Color(ftheme.ColorNameOverlayBackground)
		bg.StrokeWidth = 0
		bg.Show()
		r.surface.bottomFill.FillColor = ftheme.Color(ftheme.ColorNamePrimary)
		r.surface.bottomFill.Show()
	} else {
		bg.Hide()
		r.surface.bottomFill.Hide()
	}
	bg.Refresh()
	r.surface.bottomFill.Refresh()
	r.Layout(r.surface.Size())
}

type tabDivider struct{ widget.BaseWidget }

func newTabDivider() *tabDivider {
	d := &tabDivider{}
	d.ExtendBaseWidget(d)
	return d
}

func (d *tabDivider) CreateRenderer() fyne.WidgetRenderer {
	return &tabDividerRenderer{divider: d, line: canvas.NewLine(ftheme.Color(ftheme.ColorNameSeparator))}
}

type tabDividerRenderer struct {
	divider *tabDivider
	line    *canvas.Line
}

func (r *tabDividerRenderer) Layout(size fyne.Size) {
	y := size.Height / 2
	r.line.Position1 = fyne.NewPos(0, y)
	r.line.Position2 = fyne.NewPos(size.Width, y)
}

func (*tabDividerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, ftheme.Size(ftheme.SizeNameSeparatorThickness))
}

func (r *tabDividerRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.line} }
func (*tabDividerRenderer) Destroy()                       {}

func (r *tabDividerRenderer) Refresh() {
	r.line.StrokeColor = ftheme.Color(ftheme.ColorNameSeparator)
	r.Layout(r.divider.Size())
	canvas.Refresh(r.line)
}

type tabHeaderLayout struct{}

func (tabHeaderLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	row, div := objects[0], objects[1]
	rh := row.MinSize().Height
	row.Resize(fyne.NewSize(size.Width, rh))
	row.Move(fyne.NewPos(0, 0))
	dh := div.MinSize().Height
	div.Resize(fyne.NewSize(size.Width, dh))
	div.Move(fyne.NewPos(0, rh))
}

func (tabHeaderLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 2 {
		return fyne.Size{}
	}
	rs := objects[0].MinSize()
	return fyne.NewSize(rs.Width, rs.Height+objects[1].MinSize().Height)
}
