package main

import (
	"fmt"
	"math"
	"strings"
)

// Params are the numbers the mark is drawn from: a round badge, a halo of
// dots joined by a band of seven colors around its edge, and an H of cubes
// in its center. Every coordinate is in a square view box of Size units with
// the badge at its center.
type Params struct {
	Size   float64 // side of the view box
	Radius float64 // radius of the badge

	// The halo is a regular polygon with a dot at each corner, the first
	// at the top. Each color takes Sides sides, clockwise from the top.
	HaloR float64 // radius of the circle the corners are on
	Sides int     // sides of the polygon for each color
	Band  float64 // width of the band
	Dot   float64 // radius of a dot

	H Cubes // the H
}

// Cubes is how the H is drawn: cubes on a grid of three columns and
// CubeRows rows, seen from the front, the right and a little above. The
// faces of a cube do not touch: a gap of the badge shows between them.
type Cubes struct {
	X, Y  float64 // left and top of the front face of the first cube
	Pitch float64 // from one cube to the next, across and down
	Face  float64 // side of a front face

	// A top face is a parallelogram: its near edge is TopW wide and starts
	// TopX, TopY from the corner of the front face, and its far edge is
	// TopH above, moved right by Skew for each unit of height.
	TopX, TopY, TopW, TopH float64

	// A side face is a parallelogram: its near edge is SideH high and
	// starts SideX, SideY from the corner of the front face, and its far
	// edge is SideW to the right, moved up by 1/Skew for each unit.
	SideX, SideY, SideW, SideH float64

	Skew float64
	Gap  float64 // from the crossbar to a face that it or the next cube cuts off
}

// CubeRows is the height of the H in cubes, and crossbar the row of its bar.
const (
	CubeRows = 5
	crossbar = 2
)

// Default is the mark as published.
var Default = Params{
	Size:   512,
	Radius: 240,
	HaloR:  196,
	Sides:  3,
	Band:   22,
	Dot:    9,
	H: Cubes{
		X: 189.07, Y: 159.13, Pitch: 43.84, Face: 33.48,
		TopX: 3.52, TopY: -6.1, TopW: 31.66, TopH: 9.03,
		SideX: 39.71, SideY: -1.96, SideW: 6.42, SideH: 29.88,
		Skew: 0.836, Gap: 6,
	},
}

// Colors of the mark.
type Colors struct {
	Badge string           // the disc
	Dot   string           // the dots of the halo
	Halo  []string         // the band, clockwise from the top
	Front [CubeRows]string // the front faces, a color a row, from the top
	Side  [CubeRows]string // the side faces, in shade
	Top   [CubeRows]string // the top faces, in light; only two rows show one
}

// Spectrum is the full-color mark: a dark badge, the seven colors of the
// rainbow around it, and the H in five of them.
var Spectrum = Colors{
	Badge: "#022b3a",
	Dot:   "#ffffff",
	Halo: []string{
		"#e8352d", // red
		"#f58a1f", // orange
		"#fbd225", // yellow
		"#3fae49", // green
		"#2b7fc3", // blue
		"#3f48a8", // indigo
		"#8a3ea6", // violet
	},
	Front: [CubeRows]string{"#2b7fc3", "#3fae49", "#fbd225", "#f58a1f", "#e8352d"},
	Side:  [CubeRows]string{"#1b527e", "#28712f", "#a38818", "#9f5914", "#96221d"},
	Top:   [CubeRows]string{0: "#6aa5d5", crossbar: "#fcdf66"},
}

type point struct{ X, Y float64 }

// face is one face of a cube and its color.
type face struct {
	Points []point
	Color  string
}

// band is the part of the halo in one color, a line through its corners.
type band struct {
	Points []point
	Color  string
}

// geometry is the mark worked out from Params and Colors.
type geometry struct {
	Bands []band  // in drawing order: each one's round end covers the last
	Dots  []point // the corners of the halo
	Faces []face
}

func (p Params) center() float64 { return p.Size / 2 }

func (p Params) geometry(c Colors) geometry {
	var g geometry
	n := p.Sides * len(c.Halo)
	corner := func(i int) point {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		return point{p.center() + p.HaloR*sin, p.center() - p.HaloR*cos}
	}
	for i := 0; i < n; i++ {
		g.Dots = append(g.Dots, corner(i))
	}
	for k, color := range c.Halo {
		b := band{Color: color}
		for i := 0; i <= p.Sides; i++ {
			b.Points = append(b.Points, corner(k*p.Sides+i))
		}
		g.Bands = append(g.Bands, b)
	}

	h := p.H
	for row := 0; row < CubeRows; row++ {
		y := h.Y + float64(row)*h.Pitch
		for col := 0; col < 3; col++ {
			if col == 1 && row != crossbar {
				continue
			}
			x := h.X + float64(col)*h.Pitch
			g.Faces = append(g.Faces, face{[]point{{x, y}, {x + h.Face, y}, {x + h.Face, y + h.Face}, {x, y + h.Face}}, c.Front[row]})
			// The cube above hides a top face, and the cube to the right
			// hides a side face.
			if row == 0 || col == 1 {
				g.Faces = append(g.Faces, face{h.top(x, y, col == 1), c.Top[row]})
			}
			if col == 2 || col == 0 && row != crossbar {
				g.Faces = append(g.Faces, face{h.side(x, y, col == 0 && row == crossbar+1), c.Side[row]})
			}
		}
	}
	return g
}

// top is the top face of the cube whose front face starts at x, y. The next
// cube hides the right end of the crossbar's, which is cut off Gap before it.
func (h Cubes) top(x, y float64, cut bool) []point {
	l, near := x+h.TopX, y+h.TopY
	r, far := l+h.TopW, near-h.TopH
	shift := h.TopH * h.Skew
	if edge := x + h.Pitch - h.Gap; cut && edge < r+shift {
		return []point{{l, near}, {l + shift, far}, {edge, far}, {edge, near - (edge-r)/h.Skew}, {r, near}}
	}
	return []point{{l, near}, {l + shift, far}, {r + shift, far}, {r, near}}
}

// side is the side face of the cube whose front face starts at x, y. Under the
// crossbar, its upper corner is cut off Gap below the bar.
func (h Cubes) side(x, y float64, cut bool) []point {
	l, t := x+h.SideX, y+h.SideY
	r, up := l+h.SideW, h.SideW/h.Skew
	low := []point{{r, t - up + h.SideH}, {l, t + h.SideH}, {l, t}}
	if edge := y - h.Pitch + h.Face + h.Gap; cut && edge > t-up {
		return append(low, point{l + (t-edge)*h.Skew, edge}, point{r, edge})
	}
	return append(low, point{r, t - up})
}

// disc is path data of the badge as two half circles.
func (p Params) disc() string {
	c, r := p.center(), p.Radius
	return fmt.Sprintf("M%s %sA%s %s 0 1 1 %s %sA%s %s 0 1 1 %s %sZ",
		f(c-r), f(c), f(r), f(r), f(c+r), f(c), f(r), f(r), f(c-r), f(c))
}

// f formats a coordinate with at most two decimals and no trailing zeros,
// so the output is the same on every platform.
func f(v float64) string {
	s := fmt.Sprintf("%.2f", v)
	s = strings.TrimRight(s, "0")
	s = strings.TrimSuffix(s, ".")
	if s == "-0" {
		s = "0"
	}
	return s
}

// path is path data of a line through the points.
func path(pts []point) string {
	var b strings.Builder
	for i, q := range pts {
		if i == 0 {
			b.WriteString("M")
		} else {
			b.WriteString("L")
		}
		fmt.Fprintf(&b, "%s %s", f(q.X), f(q.Y))
	}
	return b.String()
}

func open(b *strings.Builder, p Params, title string) {
	fmt.Fprintf(b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" role="img" aria-label="%s">`,
		f(p.Size), f(p.Size), title)
	fmt.Fprintf(b, `<title>%s</title>`, title)
}

// draw writes the halo and the H, each shape in the color that paint gives.
func (g geometry) draw(b *strings.Builder, p Params, dot string, paint func(string) string) {
	fmt.Fprintf(b, `<g fill="none" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round">`, f(p.Band))
	for _, s := range g.Bands {
		fmt.Fprintf(b, `<path d="%s" stroke="%s"/>`, path(s.Points), paint(s.Color))
	}
	fmt.Fprintf(b, `</g><g fill="%s">`, dot)
	for _, d := range g.Dots {
		fmt.Fprintf(b, `<circle cx="%s" cy="%s" r="%s"/>`, f(d.X), f(d.Y), f(p.Dot))
	}
	b.WriteString(`</g>`)
	for _, s := range g.Faces {
		fmt.Fprintf(b, `<path d="%sZ" fill="%s"/>`, path(s.Points), paint(s.Color))
	}
}

// Full renders the mark in color.
func Full(p Params, c Colors) string {
	var b strings.Builder
	open(&b, p, "Holos")
	fmt.Fprintf(&b, `<path d="%s" fill="%s"/>`, p.disc(), c.Badge)
	p.geometry(c).draw(&b, p, c.Dot, func(color string) string { return color })
	b.WriteString("</svg>\n")
	return b.String()
}

// Mono renders the mark in currentColor alone: the badge, with the halo and
// the H cut out of it by a mask, so the page shows through them, and the
// dots left in the halo.
func Mono(p Params) string {
	var b strings.Builder
	open(&b, p, "Holos")
	fmt.Fprintf(&b, `<mask id="holos-cut" maskUnits="userSpaceOnUse" x="0" y="0" width="%s" height="%s">`, f(p.Size), f(p.Size))
	fmt.Fprintf(&b, `<path d="%s" fill="#fff"/>`, p.disc())
	p.geometry(Spectrum).draw(&b, p, "#fff", func(string) string { return "#000" })
	fmt.Fprintf(&b, `</mask><path d="%s" fill="currentColor" mask="url(#holos-cut)"/>`, p.disc())
	b.WriteString("</svg>\n")
	return b.String()
}
