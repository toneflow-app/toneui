// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package tabs provides horizontal and sidebar tab navigation with preserved
// page state, disabled-tab guards, and keyboard navigation.
package tabs

import (
	"image/color"
	"sync"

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

// Decorator lets external skins customize tab face rendering, selected text
// color, and whether the divider leaves a gap under the active tab.
type Decorator interface {
	SurfaceObjects() []fyne.CanvasObject
	SurfaceLayout(size fyne.Size)
	SurfaceRefresh(selected bool, bg, bottom *canvas.Rectangle)
	SelectedForeground(current fyne.Theme, variant fyne.ThemeVariant) (color.Color, bool)
	DividerGap() bool
}

var (
	decMu      sync.RWMutex
	decorators = map[theme.SkinID]func() Decorator{}
)

// RegisterDecorator registers an optional tabs Decorator for skinID.
func RegisterDecorator(skinID theme.SkinID, factory func() Decorator) {
	decMu.Lock()
	defer decMu.Unlock()
	if factory == nil {
		delete(decorators, skinID)
		return
	}
	decorators[skinID] = factory
}

func currentDecorator() Decorator {
	decMu.RLock()
	f := decorators[theme.CurrentSkin()]
	decMu.RUnlock()
	if f == nil {
		return nil
	}
	return f()
}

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

	cur.divider = newTabDivider(row)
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
	cur.divider.selected = index
	cur.divider.Refresh()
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
			if d := currentDecorator(); d != nil {
				if c, ok := d.SelectedForeground(cur.AppTheme, variant); ok {
					return c
				}
			}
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

func (s *tabSurface) CreateRenderer() fyne.WidgetRenderer {
	return &tabSurfaceRenderer{surface: s, decorators: map[theme.SkinID]Decorator{}}
}

type tabSurfaceRenderer struct {
	surface    *tabSurface
	decorators map[theme.SkinID]Decorator
}

func (r *tabSurfaceRenderer) activeDecorator() Decorator {
	id := theme.CurrentSkin()
	if id == theme.SkinFlat {
		return nil
	}
	if d, ok := r.decorators[id]; ok {
		return d
	}
	d := currentDecorator()
	if d != nil {
		r.decorators[id] = d
	}
	return d
}

func (r *tabSurfaceRenderer) Layout(size fyne.Size) {
	r.surface.background.Resize(size)
	if d := r.activeDecorator(); d != nil {
		d.SurfaceLayout(size)
	}
	bh := min(float32(2), size.Height)
	r.surface.bottomFill.Move(fyne.NewPos(0, max(0, size.Height-bh)))
	r.surface.bottomFill.Resize(fyne.NewSize(size.Width, bh))
}

func (*tabSurfaceRenderer) MinSize() fyne.Size { return fyne.Size{} }

func (r *tabSurfaceRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.surface.background}
	if d := r.activeDecorator(); d != nil {
		objs = append(objs, d.SurfaceObjects()...)
	}
	return append(objs, r.surface.bottomFill)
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
	if d := r.activeDecorator(); d != nil {
		d.SurfaceRefresh(r.surface.selected, bg, r.surface.bottomFill)
	}
	bg.Refresh()
	r.surface.bottomFill.Refresh()
	r.Layout(r.surface.Size())
}

type tabDivider struct {
	widget.BaseWidget
	row      *fyne.Container
	selected int
}

func newTabDivider(row *fyne.Container) *tabDivider {
	d := &tabDivider{row: row, selected: -1}
	d.ExtendBaseWidget(d)
	return d
}

func (d *tabDivider) CreateRenderer() fyne.WidgetRenderer {
	return &tabDividerRenderer{
		divider: d,
		left:    canvas.NewLine(ftheme.Color(ftheme.ColorNameSeparator)),
		right:   canvas.NewLine(ftheme.Color(ftheme.ColorNameSeparator)),
	}
}

type tabDividerRenderer struct {
	divider     *tabDivider
	left, right *canvas.Line
}

func (r *tabDividerRenderer) Layout(size fyne.Size) {
	start, end := float32(0), float32(0)
	if d := currentDecorator(); d != nil && d.DividerGap() {
		if sel := r.divider.selected; sel >= 0 && sel < len(r.divider.row.Objects) {
			obj := r.divider.row.Objects[sel]
			start = obj.Position().X
			end = start + obj.Size().Width
		}
	}
	y := size.Height / 2
	r.left.Position1 = fyne.NewPos(0, y)
	r.left.Position2 = fyne.NewPos(start, y)
	r.right.Position1 = fyne.NewPos(end, y)
	r.right.Position2 = fyne.NewPos(size.Width, y)
}

func (*tabDividerRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, ftheme.Size(ftheme.SizeNameSeparatorThickness))
}

func (r *tabDividerRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.left, r.right}
}
func (*tabDividerRenderer) Destroy() {}

func (r *tabDividerRenderer) Refresh() {
	c := ftheme.Color(ftheme.ColorNameSeparator)
	r.left.StrokeColor = c
	r.right.StrokeColor = c
	r.Layout(r.divider.Size())
	canvas.Refresh(r.left)
	canvas.Refresh(r.right)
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
