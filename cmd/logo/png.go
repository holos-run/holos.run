package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strconv"

	"golang.org/x/image/vector"
)

// PNG renders the full-color mark n pixels square, from the same geometry as
// the SVG, so the two cannot drift. Outside the badge it is transparent.
func PNG(p Params, c Colors, n int) []byte {
	g := p.geometry(c)
	s := float32(float64(n) / p.Size)
	cx := p.center()

	disc := image.NewAlpha(image.Rect(0, 0, n, n))
	fill(disc, s, func(z *vector.Rasterizer, s float32) { circle(z, s, point{cx, cx}, p.Radius) })

	img := image.NewNRGBA(disc.Bounds())
	paint := func(m *image.Alpha, k string) {
		draw.DrawMask(img, img.Bounds(), image.NewUniform(hex(k)), image.Point{}, m, image.Point{}, draw.Over)
	}
	paint(disc, c.Badge)

	// The bands, the dots and the faces, in the order the SVG draws them.
	// Each piece of a band is drawn over the mask on its own, so the mask is
	// their union whichever way each is wound.
	for _, l := range g.Bands {
		m := image.NewAlpha(disc.Bounds())
		for i, a := range l.Points {
			// A circle at each corner is the round join, or the round end.
			fill(m, s, func(z *vector.Rasterizer, s float32) { circle(z, s, a, p.Band/2) })
			if i == 0 {
				continue
			}
			o := l.Points[i-1]
			dx, dy := a.X-o.X, a.Y-o.Y
			k := p.Band / 2 / math.Hypot(dx, dy)
			nx, ny := -dy*k, dx*k
			fill(m, s, func(z *vector.Rasterizer, s float32) {
				poly(z, s, point{o.X + nx, o.Y + ny}, point{a.X + nx, a.Y + ny},
					point{a.X - nx, a.Y - ny}, point{o.X - nx, o.Y - ny})
			})
		}
		paint(m, l.Color)
	}
	dots := image.NewAlpha(disc.Bounds())
	for _, d := range g.Dots {
		fill(dots, s, func(z *vector.Rasterizer, s float32) { circle(z, s, d, p.Dot) })
	}
	paint(dots, c.Dot)
	for _, q := range g.Faces {
		m := image.NewAlpha(disc.Bounds())
		fill(m, s, func(z *vector.Rasterizer, s float32) { poly(z, s, q.Points...) })
		paint(m, q.Color)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		panic(err) // writing to memory cannot fail
	}
	return b.Bytes()
}

// fill rasterizes one shape, scaled by s, and draws it over the mask.
func fill(m *image.Alpha, s float32, shape func(*vector.Rasterizer, float32)) {
	b := m.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	shape(z, s)
	z.Draw(m, b, image.Opaque, image.Point{})
}

func poly(z *vector.Rasterizer, s float32, pts ...point) {
	z.MoveTo(float32(pts[0].X)*s, float32(pts[0].Y)*s)
	for _, q := range pts[1:] {
		z.LineTo(float32(q.X)*s, float32(q.Y)*s)
	}
	z.ClosePath()
}

// circle is four cubic Béziers, the usual approximation of a circle.
func circle(z *vector.Rasterizer, s float32, c point, radius float64) {
	const k = 0.5522847498
	x, y := float32(c.X)*s, float32(c.Y)*s
	r, kr := float32(radius)*s, float32(k*radius)*s
	z.MoveTo(x+r, y)
	z.CubeTo(x+r, y+kr, x+kr, y+r, x, y+r)
	z.CubeTo(x-kr, y+r, x-r, y+kr, x-r, y)
	z.CubeTo(x-r, y-kr, x-kr, y-r, x, y-r)
	z.CubeTo(x+kr, y-r, x+r, y-kr, x+r, y)
	z.ClosePath()
}

// hex parses a color written #rrggbb.
func hex(s string) color.NRGBA {
	if len(s) != 7 || s[0] != '#' {
		panic("logo: bad color " + s)
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		panic("logo: bad color " + s)
	}
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// ICO wraps one PNG in an ICO file of one image, the format browsers ask
// for at /favicon.ico when a page links no icon, such as a feed or a PDF.
// An ICO may hold a PNG as it is since Windows Vista; every browser reads it.
func ICO(pngData []byte, n int) []byte {
	side := byte(n)
	if n >= 256 {
		side = 0 // 0 means 256 in an ICO directory entry.
	}
	b := make([]byte, 0, icoHeader+len(pngData))
	b = binary.LittleEndian.AppendUint16(b, 0) // reserved
	b = binary.LittleEndian.AppendUint16(b, 1) // type: icon
	b = binary.LittleEndian.AppendUint16(b, 1) // one image
	b = append(b, side, side, 0, 0)            // width, height, no palette, reserved
	b = binary.LittleEndian.AppendUint16(b, 1) // color planes
	b = binary.LittleEndian.AppendUint16(b, 32)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(pngData)))
	b = binary.LittleEndian.AppendUint32(b, icoHeader)
	return append(b, pngData...)
}

// icoHeader is the size of an ICO header with one directory entry, and so
// the offset of its image.
const icoHeader = 6 + 16
