// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package menu provides themed action menus, dropdown menus, in-window menu
// bars, and dismissible popups with keyboard navigation.
package menu

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/button"
	"github.com/toneflow-app/toneui/selectmenu"
	"github.com/toneflow-app/toneui/separator"
	"github.com/toneflow-app/toneui/shortcuts"
	"github.com/toneflow-app/toneui/surface"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

// UseForSelectMenu installs DropdownMenu as the popup presenter for selectmenu.Select.
func UseForSelectMenu() {
	selectmenu.SetMenuPresenter(func(m *fyne.Menu, c fyne.Canvas, anchor fyne.CanvasObject, width float32) func() {
		d := NewDropdownMenu(m, c)
		d.Resize(fyne.NewSize(width, d.MinSize().Height))
		d.ShowAtRelativePosition(fyne.NewPos(0, anchor.Size().Height+4), anchor)
		return d.Hide
	})
}

// DismissiblePopup places content over a canvas and closes when tapped outside.
type DismissiblePopup struct {
	canvas   fyne.Canvas
	content  fyne.CanvasObject
	position fyne.Position
	size     fyne.Size
	overlay  *fyne.Container
	shown    bool
	onClose  func()
}

// NewDismissiblePopup creates a DismissiblePopup.
func NewDismissiblePopup(content fyne.CanvasObject, c fyne.Canvas, onClose func()) *DismissiblePopup {
	p := &DismissiblePopup{canvas: c, content: content, onClose: onClose}
	catcher := &outsideTapCatcher{onTap: p.dismiss}
	catcher.ExtendBaseWidget(catcher)
	p.overlay = container.New(dismissiblePopupLayout{popup: p}, catcher, content)
	return p
}

func (p *DismissiblePopup) Visible() bool      { return p.shown }
func (p *DismissiblePopup) MinSize() fyne.Size { return p.content.MinSize() }

func (p *DismissiblePopup) ShowAtPosition(pos fyne.Position, size fyne.Size) {
	p.position = pos
	p.size = size
	p.shown = true
	p.canvas.Overlays().Add(p.overlay)
	p.overlay.Refresh()
}

func (p *DismissiblePopup) Hide() {
	if !p.shown {
		return
	}
	p.canvas.Overlays().Remove(p.overlay)
	p.shown = false
}

func (p *DismissiblePopup) dismiss() {
	if p.shown && p.onClose != nil {
		p.onClose()
	}
}

type dismissiblePopupLayout struct{ popup *DismissiblePopup }

func (l dismissiblePopupLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	objects[0].Move(fyne.Position{})
	objects[0].Resize(size)
	objects[1].Move(l.popup.position)
	objects[1].Resize(l.popup.size)
}

func (dismissiblePopupLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

type outsideTapCatcher struct {
	widget.BaseWidget
	onTap func()
}

func (c *outsideTapCatcher) Tapped(*fyne.PointEvent) {
	if c.onTap != nil {
		c.onTap()
	}
}
func (c *outsideTapCatcher) TappedSecondary(*fyne.PointEvent) { c.Tapped(nil) }
func (*outsideTapCatcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// DropdownMenu separates consecutive options with thin rules.
type DropdownMenu struct{ *ActionMenu }

// NewDropdownMenu creates a DropdownMenu.
func NewDropdownMenu(m *fyne.Menu, c fyne.Canvas) *DropdownMenu {
	items := make([]*fyne.MenuItem, 0, max(0, 2*len(m.Items)-1))
	for i, item := range m.Items {
		items = append(items, item)
		if !item.IsSeparator && i+1 < len(m.Items) && !m.Items[i+1].IsSeparator {
			items = append(items, fyne.NewMenuItemSeparator())
		}
	}
	return &DropdownMenu{NewActionMenu(&fyne.Menu{Label: m.Label, Items: items}, nil, c)}
}

type dropdownMenuTheme struct{ theme.AppTheme }

func (c dropdownMenuTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case ftheme.ColorNameShadow:
		return c.AppTheme.Color(theme.MenuShadowColor, variant)
	case ftheme.ColorNameMenuBackground:
		return c.AppTheme.Color(theme.MenuSurfaceColor, variant)
	}
	return c.AppTheme.Color(name, variant)
}

func (c dropdownMenuTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameMenuRadius {
		return tokens.RadiusCard()
	}
	return c.AppTheme.Size(name)
}

type actionMenuTheme struct {
	dropdownMenuTheme
	floating bool
}

func (c actionMenuTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == ftheme.SizeNameInnerPadding {
		return 12
	}
	return c.dropdownMenuTheme.Size(name)
}

func (c actionMenuTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if c.floating && name == ftheme.ColorNameOverlayBackground {
		return color.NRGBA{}
	}
	if name == ftheme.ColorNameOverlayBackground {
		name = ftheme.ColorNameMenuBackground
	}
	return c.dropdownMenuTheme.Color(name, variant)
}

// ActionMenu is a themed popup menu with keyboard navigation and tooltips.
type ActionMenu struct {
	*widget.PopUp
	body          *actionMenuBody
	previousFocus fyne.Focusable
}

// NewActionMenu creates a standard ActionMenu.
func NewActionMenu(m *fyne.Menu, tooltips map[string]string, c fyne.Canvas) *ActionMenu {
	return newActionMenu(m, tooltips, c, false)
}

// NewFloatingActionMenu creates an ActionMenu on a blurred FloatingSurface.
func NewFloatingActionMenu(m *fyne.Menu, tooltips map[string]string, c fyne.Canvas) *ActionMenu {
	return newActionMenu(m, tooltips, c, true)
}

func newActionMenu(m *fyne.Menu, tooltips map[string]string, c fyne.Canvas, floating bool) *ActionMenu {
	res := &ActionMenu{body: newActionMenuBody(m, tooltips, c, floating)}
	res.PopUp = widget.NewPopUp(res.body, c)
	container.NewThemeOverride(res.PopUp, actionMenuTheme{floating: floating})
	res.body.dismiss = res.Hide
	res.body.active = res.Visible
	return res
}

func (m *ActionMenu) Hide() {
	m.body.closeChild()
	for _, b := range m.body.buttons {
		b.MouseOut()
	}
	m.PopUp.Hide()
	if m.Canvas.Focused() == m.body {
		m.Canvas.Focus(m.previousFocus)
	}
}

func (m *ActionMenu) ShowAtRelativePosition(pos fyne.Position, anchor fyne.CanvasObject) {
	loc := fyne.CurrentApp().Driver().AbsolutePositionForObject(anchor).Add(pos)
	m.showAtPosition(loc, anchor.Size().Height)
}

func (m *ActionMenu) ShowAtPosition(loc fyne.Position) { m.showAtPosition(loc, 0) }

func (m *ActionMenu) showAtPosition(loc fyne.Position, anchorHeight float32) {
	m.previousFocus = m.Canvas.Focused()
	cs := m.Canvas.Size()
	below := max(0, cs.Height-loc.Y-4)
	above := max(0, loc.Y-anchorHeight-8)
	openAbove := m.body.content.MinSize().Height > below && above > below
	m.body.maxHeight = below
	if openAbove {
		m.body.maxHeight = above
	}
	m.Resize(fyne.NewSize(max(m.Size().Width, m.MinSize().Width), m.MinSize().Height))
	loc.X = max(4, min(loc.X, cs.Width-m.Size().Width-4))
	if openAbove {
		loc.Y -= anchorHeight + m.Size().Height + 8
	}
	loc.Y = max(4, min(loc.Y, cs.Height-m.Size().Height-4))
	m.PopUp.ShowAtPosition(loc)
	m.Canvas.Focus(m.body)
}

type actionMenuBody struct {
	widget.BaseWidget
	content     fyne.CanvasObject
	scroll      *container.Scroll
	canvas      fyne.Canvas
	maxHeight   float32
	buttons     []*menuAction
	index       int
	dismiss     func()
	active      func() bool
	floating    bool
	child       *ActionMenu
	childSource *menuAction
	parent      *actionMenuBody
	horizontal  func(step int)
}

func newActionMenuBody(m *fyne.Menu, tooltips map[string]string, c fyne.Canvas, floating bool) *actionMenuBody {
	body := &actionMenuBody{index: -1, floating: floating, canvas: c}
	body.ExtendBaseWidget(body)
	var rows []fyne.CanvasObject
	for _, item := range m.Items {
		if item.IsSeparator {
			rows = append(rows, separator.New())
			continue
		}
		btn := &menuAction{
			canvas:   c,
			tooltip:  tooltips[item.Label],
			shortcut: shortcuts.Label(item.Shortcut),
			submenu:  item.ChildMenu,
		}
		if item.ChildMenu != nil {
			btn.shortcut = "›"
		}
		btn.Text, btn.Icon = item.Label, item.Icon
		btn.Alignment = widget.ButtonAlignLeading
		btn.Importance = widget.LowImportance
		btn.MenuItem = true
		if item.Checked {
			btn.Importance = widget.HighImportance
		}
		btn.OnTapped = func() {
			if body.active != nil && !body.active() {
				return
			}
			if btn.submenu != nil {
				body.openChild(btn)
				return
			}
			body.dismiss()
			if item.Action != nil {
				item.Action()
			}
		}
		btn.hovered = func() {
			if btn.submenu != nil && !btn.Disabled() {
				body.openChild(btn)
			} else {
				body.closeChild()
			}
		}
		btn.ExtendBaseWidget(btn)
		if item.Disabled {
			btn.Disable()
		}
		body.buttons = append(body.buttons, btn)
		rows = append(rows, btn)
	}
	body.content = container.New(layout.NewCustomPaddedLayout(8, 8, 10, 10), container.NewVBox(rows...))
	body.scroll = container.NewVScroll(body.content)
	return body
}

func (body *actionMenuBody) openChild(source *menuAction) {
	if body.child != nil && body.childSource == source && body.child.Visible() {
		return
	}
	body.closeChild()
	items := make([]*fyne.MenuItem, 0, len(source.submenu.Items))
	for _, item := range source.submenu.Items {
		wrapped := *item
		action := item.Action
		wrapped.Action = func() {
			body.dismiss()
			if action != nil {
				action()
			}
		}
		items = append(items, &wrapped)
	}
	child := newActionMenu(&fyne.Menu{Label: source.submenu.Label, Items: items}, nil, body.canvas, body.floating)
	child.body.parent = body
	body.child, body.childSource = child, source
	loc := fyne.CurrentApp().Driver().AbsolutePositionForObject(source)
	loc.X += source.Size().Width + 4
	loc.Y -= 8
	if loc.X+child.MinSize().Width > body.canvas.Size().Width-4 {
		loc.X -= source.Size().Width + child.MinSize().Width + 8
	}
	child.ShowAtPosition(loc)
}

func (body *actionMenuBody) closeChild() {
	if body.child == nil {
		return
	}
	child := body.child
	body.child, body.childSource = nil, nil
	child.Hide()
}

func (*actionMenuBody) TypedRune(rune) {}
func (*actionMenuBody) FocusGained()   {}
func (*actionMenuBody) FocusLost()     {}

func (body *actionMenuBody) TypedKey(event *fyne.KeyEvent) {
	if body.active != nil && !body.active() {
		return
	}
	switch event.Name {
	case fyne.KeyEscape:
		body.dismiss()
	case fyne.KeyRight:
		if body.index >= 0 && body.buttons[body.index].submenu != nil {
			body.openChild(body.buttons[body.index])
		} else if body.horizontal != nil {
			body.horizontal(1)
		}
	case fyne.KeyLeft:
		if body.parent != nil {
			body.dismiss()
		} else if body.horizontal != nil {
			body.horizontal(-1)
		}
	case fyne.KeyReturn, fyne.KeyEnter, fyne.KeySpace:
		if body.index >= 0 {
			body.buttons[body.index].Tapped(nil)
		}
	case fyne.KeyUp, fyne.KeyDown:
		if body.index >= 0 {
			body.buttons[body.index].FocusLost()
		}
		step := 1
		if event.Name == fyne.KeyUp {
			step = -1
		}
		for range body.buttons {
			body.index = (body.index + step + len(body.buttons)) % len(body.buttons)
			if !body.buttons[body.index].Disabled() {
				body.buttons[body.index].FocusGained()
				btn := body.buttons[body.index]
				top := btn.Position().Y + 8
				if top < body.scroll.Offset.Y {
					body.scroll.ScrollToOffset(fyne.NewPos(0, top))
				} else if bottom := top + btn.Size().Height; bottom > body.scroll.Offset.Y+body.scroll.Size().Height {
					body.scroll.ScrollToOffset(fyne.NewPos(0, bottom-body.scroll.Size().Height))
				}
				break
			}
		}
	}
}

func (body *actionMenuBody) CreateRenderer() fyne.WidgetRenderer {
	content := fyne.CanvasObject(body.scroll)
	if body.floating {
		content = surface.FloatingSurface(content)
	}
	return &actionMenuRenderer{WidgetRenderer: widget.NewSimpleRenderer(content), body: body}
}

type actionMenuRenderer struct {
	fyne.WidgetRenderer
	body *actionMenuBody
}

func (r *actionMenuRenderer) MinSize() fyne.Size {
	size := r.body.content.MinSize()
	if r.body.floating {
		size.Width += 16
		size.Height += 10
	}
	if h := r.body.canvas.Size().Height; h > 0 {
		size.Height = min(size.Height, max(40, h-32))
	}
	if r.body.maxHeight > 0 {
		size.Height = min(size.Height, r.body.maxHeight)
	}
	return size
}

type menuAction struct {
	button.Button
	canvas   fyne.Canvas
	tooltip  string
	popup    *widget.PopUp
	shortcut string
	submenu  *fyne.Menu
	hovered  func()
}

func (b *menuAction) MouseIn(event *desktop.MouseEvent) {
	b.MouseOut()
	b.Button.MouseIn(event)
	if b.hovered != nil {
		b.hovered()
	}
	if b.tooltip == "" {
		return
	}
	lbl := widget.NewLabel(b.tooltip)
	b.popup = widget.NewPopUp(lbl, b.canvas)
	sz := b.popup.MinSize()
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(b)
	pos.X = max(4, min(pos.X, b.canvas.Size().Width-sz.Width-4))
	pos.Y = max(4, pos.Y-sz.Height-4)
	b.popup.ShowAtPosition(pos)
}

func (b *menuAction) MouseOut() {
	b.Button.MouseOut()
	if b.popup != nil {
		b.popup.Hide()
		b.popup = nil
	}
}

func (b *menuAction) CreateRenderer() fyne.WidgetRenderer {
	base := b.Button.CreateRenderer()
	if b.shortcut == "" {
		return base
	}
	lbl := canvas.NewText(b.shortcut, ftheme.Color(ftheme.ColorNamePlaceHolder))
	lbl.TextSize = tokens.TextSizeCaption
	return &menuShortcutRenderer{WidgetRenderer: base, label: lbl, button: b}
}

type menuShortcutRenderer struct {
	fyne.WidgetRenderer
	label  *canvas.Text
	button *menuAction
}

func (r *menuShortcutRenderer) Objects() []fyne.CanvasObject {
	return append(r.WidgetRenderer.Objects(), r.label)
}

func (r *menuShortcutRenderer) MinSize() fyne.Size {
	sz := r.WidgetRenderer.MinSize()
	sz.Width += r.label.MinSize().Width + 24
	return sz
}

func (r *menuShortcutRenderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	ls := r.label.MinSize()
	r.label.Resize(ls)
	r.label.Move(fyne.NewPos(size.Width-ls.Width-12, (size.Height-ls.Height)/2))
}

func (r *menuShortcutRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	cn := ftheme.ColorNamePlaceHolder
	if r.button.Disabled() {
		cn = ftheme.ColorNameDisabled
	}
	r.label.Color = r.button.Theme().Color(cn, fyne.CurrentApp().Settings().ThemeVariant())
	r.label.Refresh()
	r.Layout(r.button.Size())
}

const (
	menuBarTitlePaddingX float32 = 10
	menuBarTitleHeight   float32 = 26
	menuBarDropdownWidth float32 = 240
)

// MenuBar renders an in-window application menu bar.
type MenuBar struct {
	widget.BaseWidget
	canvas        fyne.Canvas
	menu          *fyne.MainMenu
	titles        []*menuBarTitle
	row           *fyne.Container
	layer         *menuBarLayer
	active        int
	previousFocus fyne.Focusable
}

// NewMenuBar creates a MenuBar bound to c.
func NewMenuBar(m *fyne.MainMenu, c fyne.Canvas) *MenuBar {
	bar := &MenuBar{canvas: c, active: -1, row: container.NewHBox()}
	bar.ExtendBaseWidget(bar)
	bar.SetMenu(m)
	return bar
}

func (bar *MenuBar) SetMenu(m *fyne.MainMenu) {
	bar.Close()
	bar.menu = m
	bar.titles = bar.titles[:0]
	objs := make([]fyne.CanvasObject, 0, len(m.Items))
	for i, item := range m.Items {
		t := &menuBarTitle{bar: bar, index: i, label: item.Label}
		t.ExtendBaseWidget(t)
		bar.titles = append(bar.titles, t)
		objs = append(objs, t)
	}
	bar.row.Objects = objs
	bar.row.Refresh()
}

func (bar *MenuBar) IsOpen() bool { return bar.layer != nil }

func (bar *MenuBar) Open(index int) {
	if index < 0 || bar.menu == nil || index >= len(bar.menu.Items) {
		return
	}
	if bar.layer == nil {
		bar.previousFocus = bar.canvas.Focused()
	} else {
		bar.removeLayer()
	}
	body := newActionMenuBody(bar.menu.Items[index], nil, bar.canvas, false)
	layer := newMenuBarLayer(bar, body)
	body.active = func() bool { return bar.layer == layer }
	body.dismiss = bar.Close
	body.horizontal = func(step int) {
		count := len(bar.menu.Items)
		bar.Open((index + step + count) % count)
	}
	bar.layer, bar.active = layer, index
	bar.refreshTitles()
	title := bar.titles[index]
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(title)
	pos.Y += title.Size().Height + 2
	layer.show(pos)
	bar.canvas.Focus(body)
}

func (bar *MenuBar) Close() {
	if bar.layer == nil {
		return
	}
	focused := bar.canvas.Focused() == bar.layer.body
	bar.removeLayer()
	bar.active = -1
	bar.refreshTitles()
	if focused {
		bar.canvas.Focus(bar.previousFocus)
	}
	bar.previousFocus = nil
}

func (bar *MenuBar) removeLayer() {
	layer := bar.layer
	bar.layer = nil
	layer.body.closeChild()
	for _, b := range layer.body.buttons {
		b.MouseOut()
	}
	bar.canvas.Overlays().Remove(layer)
}

func (bar *MenuBar) refreshTitles() {
	for _, t := range bar.titles {
		t.Refresh()
	}
}

func (bar *MenuBar) titleAt(pos fyne.Position) int {
	drv := fyne.CurrentApp().Driver()
	for i, t := range bar.titles {
		origin := drv.AbsolutePositionForObject(t)
		sz := t.Size()
		if pos.X >= origin.X && pos.X < origin.X+sz.Width && pos.Y >= origin.Y && pos.Y < origin.Y+sz.Height {
			return i
		}
	}
	return -1
}

func (bar *MenuBar) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(ftheme.Color(ftheme.ColorNameBackground))
	content := container.New(layout.NewCustomPaddedLayout(3, 0, 4, 4), bar.row)
	return &menuBarRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(bg, content)), bar: bar, background: bg}
}

type menuBarRenderer struct {
	fyne.WidgetRenderer
	bar        *MenuBar
	background *canvas.Rectangle
}

// BarDecorator lets external skins customize the MenuBar background.
type BarDecorator interface {
	Refresh(bg *canvas.Rectangle)
}

var (
	barDecMu      sync.RWMutex
	barDecorators = map[theme.SkinID]func() BarDecorator{}
)

// RegisterBarDecorator registers an optional BarDecorator for skinID.
func RegisterBarDecorator(skinID theme.SkinID, factory func() BarDecorator) {
	barDecMu.Lock()
	defer barDecMu.Unlock()
	if factory == nil {
		delete(barDecorators, skinID)
		return
	}
	barDecorators[skinID] = factory
}

func (r *menuBarRenderer) Refresh() {
	r.background.FillColor = r.bar.Theme().Color(ftheme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant())
	barDecMu.RLock()
	f := barDecorators[theme.CurrentSkin()]
	barDecMu.RUnlock()
	if f != nil {
		f().Refresh(r.background)
	}
	r.background.Refresh()
	r.WidgetRenderer.Refresh()
}

type menuBarTitle struct {
	widget.BaseWidget
	bar     *MenuBar
	index   int
	label   string
	hovered bool
}

func (t *menuBarTitle) Tapped(*fyne.PointEvent) {
	if t.bar.active == t.index {
		t.bar.Close()
		return
	}
	t.bar.Open(t.index)
}
func (t *menuBarTitle) MouseIn(*desktop.MouseEvent)  { t.hovered = true; t.Refresh() }
func (*menuBarTitle) MouseMoved(*desktop.MouseEvent) {}
func (t *menuBarTitle) MouseOut()                    { t.hovered = false; t.Refresh() }
func (*menuBarTitle) Cursor() desktop.Cursor         { return desktop.DefaultCursor }

func (t *menuBarTitle) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(nil)
	bg.CornerRadius = tokens.RadiusSmall()
	text := canvas.NewText(t.label, ftheme.Color(ftheme.ColorNameForeground))
	r := &menuBarTitleRenderer{title: t, background: bg, text: text}
	r.Refresh()
	return r
}

type menuBarTitleRenderer struct {
	title      *menuBarTitle
	background *canvas.Rectangle
	text       *canvas.Text
}

func (r *menuBarTitleRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	ts := r.text.MinSize()
	r.text.Resize(ts)
	r.text.Move(fyne.NewPos((size.Width-ts.Width)/2, (size.Height-ts.Height)/2))
}

func (r *menuBarTitleRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.text.MinSize().Width+2*menuBarTitlePaddingX, menuBarTitleHeight)
}

func (r *menuBarTitleRenderer) Refresh() {
	cur := r.title.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	r.text.Text = r.title.label
	r.text.TextSize = cur.Size(ftheme.SizeNameText)
	r.text.Color = cur.Color(ftheme.ColorNameForeground, variant)
	r.background.CornerRadius = tokens.RadiusSmall()
	switch {
	case r.title.bar.active == r.title.index:
		r.background.FillColor = cur.Color(ftheme.ColorNamePressed, variant)
	case r.title.hovered:
		r.background.FillColor = cur.Color(ftheme.ColorNameHover, variant)
	default:
		r.background.FillColor = nil
	}
	r.background.Refresh()
	r.text.Refresh()
}

func (r *menuBarTitleRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.text}
}
func (*menuBarTitleRenderer) Destroy() {}

type menuBarLayer struct {
	widget.BaseWidget
	bar        *MenuBar
	body       *actionMenuBody
	surface    *fyne.Container
	background *canvas.Rectangle
}

func newMenuBarLayer(bar *MenuBar, body *actionMenuBody) *menuBarLayer {
	bg := canvas.NewRectangle(nil)
	layer := &menuBarLayer{bar: bar, body: body, background: bg}
	themed := container.NewThemeOverride(container.NewStack(bg, body), actionMenuTheme{})
	layer.surface = container.NewWithoutLayout(themed)
	layer.ExtendBaseWidget(layer)
	return layer
}

func (l *menuBarLayer) insideSurface(pos fyne.Position) bool {
	themed := l.surface.Objects[0]
	o, s := themed.Position(), themed.Size()
	return pos.X >= o.X && pos.X < o.X+s.Width && pos.Y >= o.Y && pos.Y < o.Y+s.Height
}

func (l *menuBarLayer) Tapped(event *fyne.PointEvent) {
	if l.insideSurface(event.AbsolutePosition) {
		return
	}
	if i := l.bar.titleAt(event.AbsolutePosition); i >= 0 && i != l.bar.active {
		l.bar.Open(i)
		return
	}
	l.bar.Close()
}

func (l *menuBarLayer) TappedSecondary(event *fyne.PointEvent) {
	if !l.insideSurface(event.AbsolutePosition) {
		l.bar.Close()
	}
}

func (l *menuBarLayer) MouseIn(event *desktop.MouseEvent) { l.MouseMoved(event) }
func (l *menuBarLayer) MouseMoved(event *desktop.MouseEvent) {
	if i := l.bar.titleAt(event.AbsolutePosition); i >= 0 && i != l.bar.active {
		l.bar.Open(i)
	}
}
func (*menuBarLayer) MouseOut() {}

func (l *menuBarLayer) show(pos fyne.Position) {
	cs := l.bar.canvas.Size()
	l.body.maxHeight = max(0, cs.Height-pos.Y-4)
	l.styleSurface()
	sz := l.body.MinSize()
	sz.Width = max(sz.Width, menuBarDropdownWidth)
	pos.X = max(4, min(pos.X, cs.Width-sz.Width-4))
	themed := l.surface.Objects[0]
	themed.Resize(sz)
	themed.Move(pos)
	l.Resize(cs)
	l.bar.canvas.Overlays().Add(l)
}

func (l *menuBarLayer) styleSurface() {
	cur := l.body.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	l.background.FillColor = cur.Color(ftheme.ColorNameOverlayBackground, variant)
	l.background.CornerRadius = cur.Size(ftheme.SizeNamePopupRadius)
	l.background.Shadow = canvas.Shadow{
		Color:      cur.Color(ftheme.ColorNameShadow, variant),
		BlurRadius: 14,
		Offset:     fyne.NewPos(0, 4),
		Variant:    canvas.DropShadow,
	}
	l.background.Refresh()
}

func (l *menuBarLayer) CreateRenderer() fyne.WidgetRenderer {
	return &menuBarLayerRenderer{WidgetRenderer: widget.NewSimpleRenderer(l.surface), layer: l}
}

type menuBarLayerRenderer struct {
	fyne.WidgetRenderer
	layer *menuBarLayer
}

func (r *menuBarLayerRenderer) Layout(size fyne.Size) { r.layer.surface.Resize(size) }
func (r *menuBarLayerRenderer) Refresh() {
	r.layer.styleSurface()
	r.WidgetRenderer.Refresh()
}
