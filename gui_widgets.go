//go:build !nogui

package main

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// panel is a rounded surface. With a tone it becomes a soft tinted banner.
type panel struct {
	widget.BaseWidget
	content fyne.CanvasObject
	tone    fyne.ThemeColorName
	compact bool // no padding, for badges
}

func newPanel(content fyne.CanvasObject, tone fyne.ThemeColorName) *panel {
	p := &panel{content: content, tone: tone}
	p.ExtendBaseWidget(p)
	return p
}

func (p *panel) CreateRenderer() fyne.WidgetRenderer {
	r := &panelRenderer{p: p, bg: canvas.NewRectangle(nil)}
	r.Refresh()
	return r
}

type panelRenderer struct {
	p  *panel
	bg *canvas.Rectangle
}

func (r *panelRenderer) pad() float32 {
	if r.p.compact {
		return 0
	}
	return theme.Padding() * 3
}

func (r *panelRenderer) Layout(s fyne.Size) {
	pad := r.pad()
	r.bg.Resize(s)
	r.p.content.Move(fyne.NewPos(pad, pad))
	r.p.content.Resize(fyne.NewSize(s.Width-2*pad, s.Height-2*pad))
}

func (r *panelRenderer) MinSize() fyne.Size {
	pad := r.pad()
	return r.p.content.MinSize().Add(fyne.NewSize(2*pad, 2*pad))
}

func (r *panelRenderer) Refresh() {
	if r.p.tone == "" {
		r.bg.FillColor = themeColor(colorNameCard)
		r.bg.StrokeColor = themeColor(theme.ColorNameSeparator)
	} else {
		c := themeColor(r.p.tone)
		r.bg.FillColor = tinted(c, 0x22)
		r.bg.StrokeColor = tinted(c, 0x70)
	}
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = 10
	if r.p.compact {
		r.bg.CornerRadius = 6
	}
	r.bg.Refresh()
	r.p.content.Refresh()
}

func (r *panelRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.bg, r.p.content} }
func (r *panelRenderer) Destroy()                     {}

// segment is a share of a bar, from 0 to 1.
type segment struct {
	frac float32
	tone fyne.ThemeColorName
}

// bar is a thin horizontal bar made of colored segments on a neutral track.
type bar struct {
	widget.BaseWidget
	segs   []segment
	height float32
}

func newBar(height float32, segs ...segment) *bar {
	b := &bar{segs: segs, height: height}
	b.ExtendBaseWidget(b)
	return b
}

func (b *bar) CreateRenderer() fyne.WidgetRenderer {
	r := &barRenderer{b: b, track: canvas.NewRectangle(nil)}
	r.Refresh()
	return r
}

type barRenderer struct {
	b     *bar
	track *canvas.Rectangle
	rects []*canvas.Rectangle
	size  fyne.Size
}

func (r *barRenderer) Layout(s fyne.Size) {
	r.size = s
	r.track.Resize(s)
	x := float32(0)
	for i, rect := range r.rects {
		f := r.b.segs[i].frac
		if f < 0 {
			f = 0
		}
		w := f * s.Width
		if x+w > s.Width {
			w = s.Width - x
		}
		rect.Move(fyne.NewPos(x, 0))
		rect.Resize(fyne.NewSize(w, s.Height))
		x += w
	}
}

func (r *barRenderer) MinSize() fyne.Size { return fyne.NewSize(40, r.b.height) }

func (r *barRenderer) Refresh() {
	for len(r.rects) < len(r.b.segs) {
		r.rects = append(r.rects, canvas.NewRectangle(nil))
	}
	r.rects = r.rects[:len(r.b.segs)]
	radius := r.b.height / 2
	r.track.FillColor = themeColor(theme.ColorNameSeparator)
	r.track.CornerRadius = radius
	r.track.Refresh()
	for i, rect := range r.rects {
		rect.FillColor = themeColor(r.b.segs[i].tone)
		rect.CornerRadius = radius
		rect.Refresh()
	}
	r.Layout(r.size)
}

func (r *barRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.track}
	for _, rect := range r.rects {
		objs = append(objs, rect)
	}
	return objs
}

func (r *barRenderer) Destroy() {}

// text returns a single styled run of text that follows the theme.
func text(s string, size fyne.ThemeSizeName, tone fyne.ThemeColorName, bold bool) *widget.RichText {
	t := widget.NewRichText(&widget.TextSegment{Text: s, Style: widget.RichTextStyle{
		ColorName: tone, SizeName: size, TextStyle: fyne.TextStyle{Bold: bold},
	}})
	return t
}

// para is wrapping body text in the secondary text color.
func para(s string) *widget.RichText {
	t := text(s, theme.SizeNameText, theme.ColorNamePlaceHolder, false)
	t.Wrapping = fyne.TextWrapWord
	return t
}

func setText(t *widget.RichText, s string) {
	t.Segments[0].(*widget.TextSegment).Text = s
	t.Refresh()
}

func icon(res fyne.Resource, size float32) *canvas.Image {
	img := canvas.NewImageFromResource(res)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(size, size))
	return img
}

// badge is a small tinted label such as "USB" or "System".
func badge(s string, tone fyne.ThemeColorName) fyne.CanvasObject {
	p := newPanel(text(s, theme.SizeNameCaptionText, tone, true), tone)
	p.compact = true
	return p
}

// drive icons, drawn for VeriDisk as single-color SVG shapes.
const svgHead = `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path fill-rule="evenodd" fill="#000" d="`

func svgIcon(name, d string) fyne.Resource {
	return fyne.NewStaticResource(name+".svg", []byte(svgHead+d+`"/></svg>`))
}

var (
	iconUSB = svgIcon("usb", "M9 1.5h6V8H9zM10.5 3.5v1.5h1V3.5zM12.5 3.5v1.5h1V3.5z"+
		"M8 8.5h8a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2v-10a2 2 0 0 1 2-2zM11 12v6h2v-6z")
	iconCard = svgIcon("card", "M9 2h8a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6z"+
		"M9 4.5v3.5h1.5V4.5zM12 4.5v3.5h1.5V4.5zM15 4.5v3.5h1.5V4.5z")
	iconSSD = svgIcon("ssd", "M4 3h16a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"+
		"M5 7v7h6V7zM13 7v7h6V7zM5 16.5v1.5h3v-1.5z")
	iconHDD = svgIcon("hdd", "M5 2h14a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2z"+
		"M12 4.5a5.5 5.5 0 1 0 0 11a5.5 5.5 0 1 0 0-11zM12 8.8a1.2 1.2 0 1 1 0 2.4a1.2 1.2 0 1 1 0-2.4z"+
		"M6 17.5v2h2v-2z")
	iconHeart = svgIcon("health", "M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3"+
		"c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54z")
	iconGauge = svgIcon("speed", "M12 4a10 10 0 0 0-8.66 15h17.32A10 10 0 0 0 12 4zM12 6.5a7.5 7.5 0 0 1 7.2 9.5H4.8A7.5 7.5 0 0 1 12 6.5z"+
		"M16.6 8.6l-3.3 5.2a1.6 1.6 0 1 1-2.2-1.3z")
	iconShield = svgIcon("verify", "M12 1.5l9 4v6c0 5.5-3.8 10.2-9 11.5C6.8 21.7 3 17 3 11.5v-6z"+
		"M10.6 13.6l-2.5-2.5-1.4 1.4 3.9 3.9 7-7-1.4-1.4z")
	iconErase = svgIcon("erase", "M9 3h6l1 1.5h4V7H4V4.5h4zM5.5 8h13l-1 13a1.5 1.5 0 0 1-1.5 1.5H8A1.5 1.5 0 0 1 6.5 21z"+
		"M9.5 10.5v9h1.5v-9zM13 10.5v9h1.5v-9z")
)

// driveIcon picks an icon from what the system reports about a disk.
func driveIcon(bus, model string, removable bool) fyne.Resource {
	b, m := strings.ToUpper(bus), strings.ToUpper(model)
	switch {
	case strings.Contains(b, "SD") || strings.Contains(b, "MMC") || strings.Contains(m, "CARD") || strings.Contains(m, "SD/"):
		return iconCard
	case b == "USB" || (removable && b != "NVME" && b != "SATA"):
		return iconUSB
	case b == "NVME" || strings.Contains(m, "SSD"):
		return iconSSD
	}
	return iconHDD
}
