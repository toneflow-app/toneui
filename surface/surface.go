// Copyright 2026 Ruan Felisbino (https://ruan.sh)
// SPDX-License-Identifier: Apache-2.0

// Package surface provides workspace panels, floating blurred surfaces,
// selectable row surfaces, selection outlines, and navigation sidebar rows.
package surface

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	ftheme "fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/toneflow-app/toneui/theme"
	"github.com/toneflow-app/toneui/tokens"
)

const rowFocusInset float32 = 3

// RowState describes the interaction state of a selectable row.
type RowState struct {
	Selected  bool
	Hovered   bool
	Focused   bool
	Disabled  bool
	Alternate bool
}

// RowSurface owns the background and focus rectangles of a custom row
// renderer so every list shares selection, hover, and focus treatments.
type RowSurface struct {
	Background *canvas.Rectangle
	Focus      *canvas.Rectangle
}

// NewRow creates a RowSurface using the shared radius tokens.
func NewRow() RowSurface {
	s := RowSurface{
		Background: canvas.NewRectangle(color.Transparent),
		Focus:      canvas.NewRectangle(color.Transparent),
	}
	s.Background.CornerRadius = tokens.RadiusCard()
	s.Focus.CornerRadius = tokens.RadiusSmall()
	return s
}

// Objects returns the surface layers to place beneath row content.
func (s RowSurface) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{s.Background, s.Focus}
}

func (s RowSurface) Layout(size fyne.Size) {
	h := tokens.StrokeHairline
	s.Background.Move(fyne.NewPos(h/2, h/2))
	s.Background.Resize(fyne.NewSize(max(0, size.Width-h), max(0, size.Height-h)))
	s.Focus.Move(fyne.NewPos(rowFocusInset, rowFocusInset))
	s.Focus.Resize(fyne.NewSize(max(0, size.Width-2*rowFocusInset), max(0, size.Height-2*rowFocusInset)))
}

func (s RowSurface) Apply(state RowState) {
	bg := s.Background
	bg.FillColor = color.Transparent
	bg.StrokeColor = color.Transparent
	bg.StrokeWidth = 0
	bg.CornerRadius = tokens.RadiusCard()
	s.Focus.CornerRadius = tokens.RadiusSmall()
	switch {
	case state.Selected:
		bg.FillColor = ftheme.Color(ftheme.ColorNameSelection)
		bg.StrokeColor = ftheme.Color(theme.RowSelectionOutline)
		bg.StrokeWidth = tokens.StrokeHairline
	case state.Hovered && !state.Disabled:
		bg.FillColor = ftheme.Color(ftheme.ColorNameHover)
	case state.Alternate:
		bg.FillColor = ftheme.Color(theme.RowAlternateColor)
	}
	s.Focus.FillColor = color.Transparent
	s.Focus.StrokeWidth = 0
	if state.Focused && !state.Disabled {
		s.Focus.StrokeColor = ftheme.Color(ftheme.ColorNameFocus)
		s.Focus.StrokeWidth = tokens.StrokeHairline
	}
	bg.Refresh()
	s.Focus.Refresh()
}

// WindowCorners names the window corners a panel sits at.
type WindowCorners struct{ TopLeft, TopRight bool }

// AtWindowCorners rounds the corners of a workspace panel sitting at window corners.
func AtWindowCorners(panel fyne.CanvasObject, corners WindowCorners) fyne.CanvasObject {
	if rounded, ok := panel.(*roundedPanel); ok {
		rounded.windowCorners = corners
		rounded.Refresh()
	}
	return panel
}

type roundedPanel struct {
	widget.BaseWidget
	content       fyne.CanvasObject
	outlined      bool
	fill          fyne.ThemeColorName
	windowCorners WindowCorners
}

func (p *roundedPanel) fillColor() fyne.ThemeColorName {
	if p.fill != "" {
		return p.fill
	}
	return theme.PanelColor
}

// PrimaryWorkspacePanel frames main workspace content with a heading bar and
// flush interior inside its hairline outline.
func PrimaryWorkspacePanel(heading, content fyne.CanvasObject) fyne.CanvasObject {
	hdr := container.New(layout.NewCustomPaddedLayout(8, 6, 18, 18), heading)
	h := tokens.StrokeHairline
	flush := container.New(layout.NewCustomPaddedLayout(0, h, h, h), content)
	p := &roundedPanel{
		content:  container.NewBorder(hdr, nil, nil, nil, flush),
		outlined: true,
		fill:     theme.TimelineHeaderSurface,
	}
	p.ExtendBaseWidget(p)
	return p
}

// Panel frames content with a bold title heading.
func Panel(title string, content fyne.CanvasObject) fyne.CanvasObject {
	heading := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return PanelWithHeader(heading, content)
}

// PanelWithHeader frames content with a custom heading without an outline.
func PanelWithHeader(heading, content fyne.CanvasObject) fyne.CanvasObject {
	return panelWithHeader(heading, content, false)
}

// WorkspacePanel frames content as an outlined workspace panel with a heading.
func WorkspacePanel(heading, content fyne.CanvasObject) fyne.CanvasObject {
	return panelWithHeader(heading, content, true)
}

// WorkspaceSurface frames content as an outlined workspace panel without a heading.
func WorkspaceSurface(content fyne.CanvasObject) fyne.CanvasObject {
	p := &roundedPanel{
		content:  container.New(layout.NewCustomPaddedLayout(8, 12, 18, 18), content),
		outlined: true,
	}
	p.ExtendBaseWidget(p)
	return p
}

// CompactWorkspacePanel frames single-row bars with tighter padding.
func CompactWorkspacePanel(content fyne.CanvasObject) fyne.CanvasObject {
	p := &roundedPanel{
		content:  container.New(layout.NewCustomPaddedLayout(6, 6, 14, 14), content),
		outlined: true,
	}
	p.ExtendBaseWidget(p)
	return p
}

func panelWithHeader(heading, content fyne.CanvasObject, outlined bool) fyne.CanvasObject {
	body := container.NewBorder(heading, nil, nil, nil, content)
	padded := container.New(layout.NewCustomPaddedLayout(8, 12, 18, 18), body)
	p := &roundedPanel{content: padded, outlined: outlined}
	p.ExtendBaseWidget(p)
	return p
}

func (p *roundedPanel) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(ftheme.Color(p.fillColor()))
	if p.outlined {
		bg.StrokeWidth = tokens.StrokeHairline
	}
	r := &panelRenderer{background: bg, panel: p}
	r.Refresh()
	return r
}

type panelRenderer struct {
	background *canvas.Rectangle
	panel      *roundedPanel
}

func (r *panelRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	r.panel.content.Resize(size)
}

func (r *panelRenderer) MinSize() fyne.Size { return r.panel.content.MinSize() }

func (r *panelRenderer) Refresh() {
	r.background.FillColor = ftheme.Color(r.panel.fillColor())
	r.background.CornerRadius = tokens.RadiusSurface()
	if r.panel.windowCorners.TopLeft {
		r.background.TopLeftCornerRadius = tokens.RadiusSurfaceBase
	} else {
		r.background.TopLeftCornerRadius = 0
	}
	if r.panel.windowCorners.TopRight {
		r.background.TopRightCornerRadius = tokens.RadiusSurfaceBase
	} else {
		r.background.TopRightCornerRadius = 0
	}
	if r.panel.outlined {
		r.background.StrokeColor = ftheme.Color(theme.PanelBorderColor)
		r.background.StrokeWidth = tokens.StrokeHairline
	}
	r.background.Refresh()
	r.Layout(r.panel.Size())
	r.panel.content.Refresh()
}

func (r *panelRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.panel.content}
}

func (*panelRenderer) Destroy() {}

const (
	floatingSurfacePaddingX float32 = 8
	floatingSurfacePaddingY float32 = 5
)

type floatingSurface struct {
	widget.BaseWidget
	content fyne.CanvasObject
}

// FloatingSurface places content on a translucent, blurred surface suitable
// for controls floating above a workspace.
func FloatingSurface(content fyne.CanvasObject) fyne.CanvasObject {
	s := &floatingSurface{content: content}
	s.ExtendBaseWidget(s)
	return s
}

func (s *floatingSurface) CreateRenderer() fyne.WidgetRenderer {
	blur := canvas.NewBlur(14)
	blur.CornerRadius = tokens.RadiusSurface()
	bg := canvas.NewRectangle(ftheme.Color(theme.FloatingSurfaceColor))
	bg.CornerRadius = tokens.RadiusSurface()
	bg.Shadow = canvas.Shadow{
		Color:      ftheme.Color(ftheme.ColorNameShadow),
		BlurRadius: 10,
		Offset:     fyne.NewPos(0, 3),
		Spread:     1,
		Variant:    canvas.DropShadow,
	}
	body := container.New(&floatingSurfaceLayout{}, s.content)
	stack := container.NewStack(blur, bg, body)
	r := &floatingSurfaceRenderer{
		WidgetRenderer: widget.NewSimpleRenderer(stack),
		blur:           blur,
		background:     bg,
	}
	r.Refresh()
	return r
}

type floatingSurfaceLayout struct{}

func (floatingSurfaceLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	objects[0].Move(fyne.NewPos(floatingSurfacePaddingX, floatingSurfacePaddingY))
	objects[0].Resize(fyne.NewSize(
		max(0, size.Width-2*floatingSurfacePaddingX),
		max(0, size.Height-2*floatingSurfacePaddingY),
	))
}

func (floatingSurfaceLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.Size{}
	}
	size := objects[0].MinSize()
	return fyne.NewSize(size.Width+2*floatingSurfacePaddingX, size.Height+2*floatingSurfacePaddingY)
}

type floatingSurfaceRenderer struct {
	fyne.WidgetRenderer
	blur       *canvas.Blur
	background *canvas.Rectangle
}

func (r *floatingSurfaceRenderer) Refresh() {
	r.blur.Refresh()
	rad := tokens.RadiusSurface()
	r.blur.CornerRadius, r.background.CornerRadius = rad, rad
	r.background.FillColor = ftheme.Color(theme.FloatingSurfaceColor)
	r.background.StrokeWidth = tokens.StrokeHairline
	r.background.StrokeColor = ftheme.Color(theme.PanelBorderColor)
	r.background.Shadow.Color = ftheme.Color(ftheme.ColorNameShadow)
	r.WidgetRenderer.Refresh()
}

// SelectionRow adds a themed selection outline around row content.
type SelectionRow struct {
	widget.BaseWidget
	Content  fyne.CanvasObject
	selected bool
}

// NewSelectionRow wraps content in a SelectionRow.
func NewSelectionRow(content fyne.CanvasObject) *SelectionRow {
	row := &SelectionRow{Content: content}
	row.ExtendBaseWidget(row)
	return row
}

func (row *SelectionRow) SetSelected(selected bool) {
	row.selected = selected
	row.Refresh()
}

func (row *SelectionRow) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	r := &selectionRowRenderer{row: row, border: border}
	r.Refresh()
	return r
}

type selectionRowRenderer struct {
	row    *SelectionRow
	border *canvas.Rectangle
}

func (r *selectionRowRenderer) Layout(size fyne.Size) {
	r.row.Content.Resize(size)
	r.border.Move(fyne.NewPos(0.5, 0.5))
	r.border.Resize(fyne.NewSize(max(0, size.Width-1), max(0, size.Height-1)))
}

func (r *selectionRowRenderer) MinSize() fyne.Size { return r.row.Content.MinSize() }

func (r *selectionRowRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.row.Content, r.border}
}

func (*selectionRowRenderer) Destroy() {}

func (r *selectionRowRenderer) Refresh() {
	th := r.row.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	r.border.CornerRadius = th.Size(ftheme.SizeNameSelectionRadius)
	r.border.StrokeColor = th.Color(theme.SelectionBorderColor, variant)
	r.border.StrokeWidth = tokens.StrokeHairline
	if r.row.selected {
		r.border.Show()
	} else {
		r.border.Hide()
	}
	r.border.Refresh()
}

// NavigationRow is a selectable sidebar item with icon, optional number, and title.
type NavigationRow struct {
	widget.DisableableWidget
	icon     fyne.Resource
	number   string
	title    string
	tapped   func()
	OnKey    func(*fyne.KeyEvent) bool
	selected bool
	hovered  bool
	focused  bool
}

// NewNavigationRow creates a NavigationRow.
func NewNavigationRow(icon fyne.Resource, number, title string, tapped func()) *NavigationRow {
	row := &NavigationRow{icon: icon, number: number, title: title, tapped: tapped}
	row.ExtendBaseWidget(row)
	return row
}

func (row *NavigationRow) SetSelected(selected bool) {
	if row.selected != selected {
		row.selected = selected
		row.Refresh()
	}
}

func (row *NavigationRow) Selected() bool { return row.selected }

func (row *NavigationRow) Tapped(*fyne.PointEvent) {
	if !row.Disabled() && row.tapped != nil {
		row.tapped()
	}
}

func (*NavigationRow) Cursor() desktop.Cursor             { return desktop.PointerCursor }
func (row *NavigationRow) MouseIn(*desktop.MouseEvent)    { row.hovered = true; row.Refresh() }
func (*NavigationRow) MouseMoved(*desktop.MouseEvent)     {}
func (row *NavigationRow) MouseOut()                      { row.hovered = false; row.Refresh() }
func (row *NavigationRow) FocusGained()                   { row.focused = true; row.Refresh() }
func (row *NavigationRow) FocusLost()                     { row.focused = false; row.Refresh() }
func (*NavigationRow) TypedRune(rune)                     {}
func (row *NavigationRow) TypedKey(event *fyne.KeyEvent) {
	if row.Disabled() || (row.OnKey != nil && row.OnKey(event)) {
		return
	}
	if event.Name == fyne.KeySpace || event.Name == fyne.KeyReturn || event.Name == fyne.KeyEnter {
		row.Tapped(nil)
	}
}

func (row *NavigationRow) CreateRenderer() fyne.WidgetRenderer {
	r := &navigationRowRenderer{
		row:     row,
		surface: NewRow(),
		icon:    canvas.NewImageFromResource(nil),
		number:  canvas.NewText(row.number, color.Transparent),
		title:   widget.NewLabel(row.title),
	}
	r.icon.FillMode = canvas.ImageFillContain
	r.title.Truncation = fyne.TextTruncateEllipsis
	r.Refresh()
	return r
}

type navigationRowRenderer struct {
	row     *NavigationRow
	surface RowSurface
	icon    *canvas.Image
	number  *canvas.Text
	title   *widget.Label
}

const (
	navigationRowHeight float32 = 38
	navIconSize         float32 = 18
	navNumberGap        float32 = 26
)

func (r *navigationRowRenderer) Layout(size fyne.Size) {
	r.surface.Layout(size)
	pad := ftheme.Padding() * 2
	r.icon.Move(fyne.NewPos(pad, (size.Height-navIconSize)/2))
	r.icon.Resize(fyne.NewSize(navIconSize, navIconSize))
	x := pad + navIconSize + ftheme.Padding()*2
	if r.row.number != "" {
		ns := r.number.MinSize()
		r.number.Move(fyne.NewPos(x, (size.Height-ns.Height)/2))
		r.number.Resize(ns)
		x += navNumberGap
	}
	ts := r.title.MinSize()
	r.title.Move(fyne.NewPos(x-ftheme.InnerPadding(), (size.Height-ts.Height)/2))
	r.title.Resize(fyne.NewSize(max(0, size.Width-x), ts.Height))
}

func (r *navigationRowRenderer) MinSize() fyne.Size {
	return fyne.NewSize(navIconSize+ftheme.Padding()*8+navNumberGap, navigationRowHeight)
}

func (r *navigationRowRenderer) Refresh() {
	row := r.row
	r.surface.Apply(RowState{Selected: row.selected, Hovered: row.hovered, Focused: row.focused})
	iconColor := ftheme.ColorNameForeground
	if row.Disabled() {
		iconColor = ftheme.ColorNameDisabled
	} else if row.selected {
		iconColor = ftheme.ColorNamePrimary
	}
	if row.icon != nil {
		r.icon.Resource = ftheme.NewColoredResource(row.icon, iconColor)
	}
	if row.Disabled() {
		r.title.Importance = widget.LowImportance
	} else {
		r.title.Importance = widget.MediumImportance
	}
	r.icon.Refresh()
	r.number.Text = row.number
	r.number.Color = ftheme.Color(ftheme.ColorNamePlaceHolder)
	r.number.TextStyle = fyne.TextStyle{Monospace: true}
	r.number.Refresh()
	r.title.TextStyle = fyne.TextStyle{Bold: row.selected}
	r.title.SetText(row.title)
	r.surface.Background.Refresh()
	r.surface.Focus.Refresh()
}

func (r *navigationRowRenderer) Objects() []fyne.CanvasObject {
	return append(r.surface.Objects(), r.icon, r.number, r.title)
}

func (*navigationRowRenderer) Destroy() {}

// NavigationSidebar wraps scrollable navigation in a fixed-width workspace surface.
func NavigationSidebar(width float32, hdr, rows fyne.CanvasObject) fyne.CanvasObject {
	content := container.NewBorder(hdr, nil, nil, nil, container.NewVScroll(rows))
	return container.New(&navigationWidth{width: width}, WorkspaceSurface(content))
}

type navigationWidth struct{ width float32 }

func (f *navigationWidth) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(f.width, objects[0].MinSize().Height)
}

func (*navigationWidth) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
}
