package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"

	"spire-deck-manager/internal/analyze"
)

// The deck volume is drawn as a real 3D cuboid: width = attack, height =
// velocity, depth = block, all on a *shared* scale so the cube's shape honestly
// reflects the ratio between axes (and its overall size reflects magnitude).
// The cuboid is isometrically projected, its three visible faces are
// Lambert-shaded and tinted by axis, and the result is rasterized onto a
// half-block pixel canvas (each character cell = two vertically stacked colored
// pixels via "▀"), giving far higher fidelity than line-art ASCII.

// DefaultCubeYaw is the resting view angle; the TUI varies it for rotation.
const DefaultCubeYaw = 0.62 // radians (~35°)

const (
	cubePitch      = 0.50 // radians, tilt toward the camera (~29°)
	cubeScale      = 26.0 // sub-pixels per world unit (braille canvas: 2×4 per char)
	cubeFloorE     = 0.20 // minimum half-extent so a zero axis still shows a sliver
	cubeMargin     = 1    // empty pixels around the rotation envelope
	cubeAmbient    = 0.40
	cubeAxisExtend = 0.70 // world units the axis arrows reach beyond the cube faces
	axisDepth      = -1e6 // z-buffer depth for axes — behind all cube geometry
)

var (
	faceColor     = mustHex("#6f7782") // neutral slate for the lit faces
	axisAttackCol = mustHex("#ff5555") // red  — attack / width
	axisBlockCol  = mustHex("#5555ff") // blue — block  / depth
	axisVeloCol   = mustHex("#55ff55") // green — velocity / height
	lightDir      = norm3(vec3{-0.4, 0.7, 0.65})
)

// volumeCube renders the shaded 3D cube (viewed at yaw) plus the axis legend.
func volumeCube(v analyze.Volume, yaw float64) string {
	cv := buildCubeCanvas(v, yaw)

	var b strings.Builder
	b.WriteString(cv.String("  "))
	fmt.Fprintf(&b, "  %s\n", axisLabel("width",  attackBarStyle,   "Attack",   fmt.Sprintf("%3.0f%%", v.AttackScore*100)))
	fmt.Fprintf(&b, "  %s\n", axisLabel("depth",  blockBarStyle,    "Block",    fmt.Sprintf("%3.0f%%", v.BlockScore*100)))
	fmt.Fprintf(&b, "  %s\n", axisLabel("height", velocityBarStyle, "Velocity", fmt.Sprintf("×%.1f",  v.Velocity)))
	return b.String()
}

func axisLabel(dim string, style lipgloss.Style, name, value string) string {
	return subtleStyle.Render(fmt.Sprintf("%-7s = ", dim)) + style.Render(fmt.Sprintf("%-8s %s", name, value))
}

// buildCubeCanvas projects and rasterizes the cuboid for a deck at view angle
// yaw. The canvas is sized to the cube's full rotation envelope so the cube
// stays centered and doesn't jitter as yaw changes; its overall size still
// scales with the deck's magnitude.
func buildCubeCanvas(v analyze.Volume, yaw float64) *canvas {
	ax := extent(v.AttackScore)
	ay := extent(volumeVelNorm(v.Velocity))
	az := extent(v.BlockScore)

	// Axis origin = back-bottom-left corner; tips extend beyond each face.
	orig := vec3{-ax, -ay, -az}
	xTip := vec3{ax + cubeAxisExtend, -ay, -az} // +x = attack
	yTip := vec3{-ax, ay + cubeAxisExtend, -az} // +y = velocity
	zTip := vec3{-ax, -ay, az + cubeAxisExtend} // +z = block

	hw, hh := rotationBounds(ax, ay, az, []vec3{xTip, yTip, zTip})
	cw := 2 * (hw + cubeMargin)
	if cw%2 != 0 {
		cw++
	}
	ch := 2 * (hh + cubeMargin)
	if ch%4 != 0 {
		ch += 4 - ch%4
	}
	cv := newCanvas(cw, ch)
	cx, cy := float64(cw)/2, float64(ch)/2

	// Draw axes first so cube faces overwrite them via the z-buffer.
	drawAxisLine(cv, orig, xTip, yaw, cx, cy, axisAttackCol)
	drawAxisLine(cv, orig, yTip, yaw, cx, cy, axisVeloCol)
	drawAxisLine(cv, orig, zTip, yaw, cx, cy, axisBlockCol)

	verts := cubeVerts(ax, ay, az)
	for _, f := range cubeFaces {
		rn := rotate(f.normal, yaw)
		if rn.z <= 0 { // back face, hidden
			continue
		}
		bright := cubeAmbient + (1-cubeAmbient)*math.Max(0, dot3(norm3(rn), lightDir))
		col := shade(faceColor, bright)

		var p [4][3]float64
		for i, vi := range f.idx {
			sx, sy, dz := project(verts[vi], yaw)
			p[i] = [3]float64{cx + sx, cy + sy, dz}
		}
		cv.tri(p[0], p[1], p[2], col)
		cv.tri(p[0], p[2], p[3], col)
	}
	return cv
}

// extent maps a 0..1 axis score to a world half-extent on the shared scale.
func extent(score float64) float64 {
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}
	return cubeFloorE + (1-cubeFloorE)*score
}

func cubeVerts(ax, ay, az float64) [8]vec3 {
	s := func(i, j, k float64) vec3 { return vec3{i * ax, j * ay, k * az} }
	return [8]vec3{
		s(-1, -1, -1), s(1, -1, -1), s(1, 1, -1), s(-1, 1, -1),
		s(-1, -1, 1), s(1, -1, 1), s(1, 1, 1), s(-1, 1, 1),
	}
}

var cubeFaces = []struct {
	idx    [4]int
	normal vec3
}{
	{[4]int{1, 2, 6, 5}, vec3{1, 0, 0}},  // +x
	{[4]int{0, 4, 7, 3}, vec3{-1, 0, 0}}, // -x
	{[4]int{3, 7, 6, 2}, vec3{0, 1, 0}},  // +y (top)
	{[4]int{0, 1, 5, 4}, vec3{0, -1, 0}},
	{[4]int{4, 5, 6, 7}, vec3{0, 0, 1}}, // +z (front)
	{[4]int{0, 3, 2, 1}, vec3{0, 0, -1}},
}

// --- 3D math -------------------------------------------------------------

type vec3 struct{ x, y, z float64 }

func rotate(v vec3, yaw float64) vec3 { return rotateX(rotateY(v, yaw), cubePitch) }

func rotateY(v vec3, a float64) vec3 {
	s, c := math.Sin(a), math.Cos(a)
	return vec3{v.x*c + v.z*s, v.y, -v.x*s + v.z*c}
}

func rotateX(v vec3, a float64) vec3 {
	s, c := math.Sin(a), math.Cos(a)
	return vec3{v.x, v.y*c - v.z*s, v.y*s + v.z*c}
}

// project returns screen x, screen y (down-positive), and depth (toward camera).
func project(v vec3, yaw float64) (sx, sy, depth float64) {
	r := rotate(v, yaw)
	return r.x * cubeScale, -r.y * cubeScale, r.z
}

// rotationBounds returns the half-width/height in pixels needed to hold the
// cube and any extra points (e.g. axis tips) at *any* yaw, so the canvas
// stays fixed while it spins.
func rotationBounds(ax, ay, az float64, extra []vec3) (int, int) {
	verts := cubeVerts(ax, ay, az)
	var mx, my float64
	const samples = 48
	for i := 0; i < samples; i++ {
		yaw := 2 * math.Pi * float64(i) / samples
		for _, v := range verts {
			sx, sy, _ := project(v, yaw)
			mx = math.Max(mx, math.Abs(sx))
			my = math.Max(my, math.Abs(sy))
		}
		for _, v := range extra {
			sx, sy, _ := project(v, yaw)
			mx = math.Max(mx, math.Abs(sx))
			my = math.Max(my, math.Abs(sy))
		}
	}
	return int(math.Ceil(mx)), int(math.Ceil(my))
}

func dot3(a, b vec3) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }

func norm3(v vec3) vec3 {
	l := math.Sqrt(dot3(v, v))
	if l == 0 {
		return v
	}
	return vec3{v.x / l, v.y / l, v.z / l}
}

// --- half-block pixel canvas --------------------------------------------

type pixel struct {
	set bool
	c   colorful.Color
}

type canvas struct {
	w, h int
	pix  []pixel
	z    []float64
}

func newCanvas(w, h int) *canvas {
	cv := &canvas{w: w, h: h, pix: make([]pixel, w*h), z: make([]float64, w*h)}
	for i := range cv.z {
		cv.z[i] = math.Inf(-1)
	}
	return cv
}

func (cv *canvas) plot(x, y int, depth float64, c colorful.Color) {
	if x < 0 || x >= cv.w || y < 0 || y >= cv.h {
		return
	}
	i := y*cv.w + x
	if !cv.pix[i].set || depth > cv.z[i] {
		cv.pix[i] = pixel{true, c}
		cv.z[i] = depth
	}
}

// tri fills a triangle (points are {x, y, depth}) with z-buffering.
func (cv *canvas) tri(a, b, c [3]float64, col colorful.Color) {
	minX := int(math.Floor(min3(a[0], b[0], c[0])))
	maxX := int(math.Ceil(max3(a[0], b[0], c[0])))
	minY := int(math.Floor(min3(a[1], b[1], c[1])))
	maxY := int(math.Ceil(max3(a[1], b[1], c[1])))
	if minX < 0 {
		minX = 0
	}
	if minY < 0 {
		minY = 0
	}
	if maxX >= cv.w {
		maxX = cv.w - 1
	}
	if maxY >= cv.h {
		maxY = cv.h - 1
	}
	area := edge(a, b, c)
	if area == 0 {
		return
	}
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			p := [3]float64{float64(x) + 0.5, float64(y) + 0.5, 0}
			w0, w1, w2 := edge(b, c, p), edge(c, a, p), edge(a, b, p)
			inside := (w0 >= 0 && w1 >= 0 && w2 >= 0) || (w0 <= 0 && w1 <= 0 && w2 <= 0)
			if !inside {
				continue
			}
			depth := (w0*a[2] + w1*b[2] + w2*c[2]) / area
			cv.plot(x, y, depth, col)
		}
	}
}

// String renders the canvas using braille characters (U+2800–U+28FF). Each
// terminal character packs a 2×4 sub-pixel block; filled sub-pixels are
// rendered in the averaged color of that block. The full canvas height is
// always emitted (never trimmed top/bottom) so that content below the cube
// stays at a fixed vertical position as the cube rotates.
func (cv *canvas) String(indent string) string {
	if cv.filled() == 0 {
		return ""
	}
	var b strings.Builder
	for py := 0; py < cv.h; py += 4 {
		b.WriteString(indent)
		var row strings.Builder
		for px := 0; px < cv.w; px += 2 {
			row.WriteString(brailleCell(cv, px, py))
		}
		b.WriteString(strings.TrimRight(row.String(), " "))
		b.WriteByte('\n')
	}
	return b.String()
}

func (cv *canvas) at(x, y int) pixel {
	if x < 0 || x >= cv.w || y < 0 || y >= cv.h {
		return pixel{}
	}
	return cv.pix[y*cv.w+x]
}

// brailleBit maps (col 0-1, row 0-3) within a 2×4 sub-pixel block to its
// braille dot bit in the Unicode range U+2800–U+28FF.
var brailleBit = [4][2]byte{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

func brailleCell(cv *canvas, px, py int) string {
	var bits uint32
	var totalR, totalG, totalB float64
	n := 0
	for dy := 0; dy < 4; dy++ {
		for dx := 0; dx < 2; dx++ {
			p := cv.at(px+dx, py+dy)
			if p.set {
				bits |= uint32(brailleBit[dy][dx])
				totalR += p.c.R
				totalG += p.c.G
				totalB += p.c.B
				n++
			}
		}
	}
	if n == 0 {
		return " "
	}
	avg := colorful.Color{R: totalR / float64(n), G: totalG / float64(n), B: totalB / float64(n)}
	return lipgloss.NewStyle().Foreground(toLip(avg)).Render(string(rune(0x2800 + bits)))
}

func (cv *canvas) filled() int {
	n := 0
	for _, p := range cv.pix {
		if p.set {
			n++
		}
	}
	return n
}

// bounds returns the pixel bounding box of set pixels (maxX < 0 if empty).
func (cv *canvas) bounds() (minX, minY, maxX, maxY int) {
	minX, minY, maxX, maxY = cv.w, cv.h, -1, -1
	for y := 0; y < cv.h; y++ {
		for x := 0; x < cv.w; x++ {
			if cv.pix[y*cv.w+x].set {
				minX, maxX = min(minX, x), max(maxX, x)
				minY, maxY = min(minY, y), max(maxY, y)
			}
		}
	}
	return
}

// occupiedBounds returns the pixel width and height of the drawn shape.
func (cv *canvas) occupiedBounds() (w, h int) {
	minX, minY, maxX, maxY := cv.bounds()
	if maxX < 0 {
		return 0, 0
	}
	return maxX - minX + 1, maxY - minY + 1
}

// --- axis drawing helpers -----------------------------------------------

func drawAxisLine(cv *canvas, from, to vec3, yaw, cx, cy float64, c colorful.Color) {
	fx, fy, _ := project(from, yaw)
	tx, ty, _ := project(to, yaw)
	x0 := int(math.Round(cx + fx))
	y0 := int(math.Round(cy + fy))
	x1 := int(math.Round(cx + tx))
	y1 := int(math.Round(cy + ty))
	cv.line(x0, y0, x1, y1, axisDepth, c)
	cv.arrowTip(x0, y0, x1, y1, axisDepth, c)
}

func (cv *canvas) line(x0, y0, x1, y1 int, depth float64, c colorful.Color) {
	dx := iabs(x1 - x0)
	dy := iabs(y1 - y0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		cv.plot(x0, y0, depth, c)
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func (cv *canvas) arrowTip(x0, y0, x1, y1 int, depth float64, c colorful.Color) {
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	l := math.Sqrt(dx*dx + dy*dy)
	if l < 6 {
		return
	}
	dx /= l
	dy /= l
	bx := float64(x1) - dx*10
	by := float64(y1) - dy*10
	cv.tri(
		[3]float64{float64(x1), float64(y1), depth},
		[3]float64{bx + (-dy)*5, by + dx*5, depth},
		[3]float64{bx - (-dy)*5, by - dx*5, depth},
		c,
	)
}

func iabs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// --- color & misc helpers -----------------------------------------------

func mustHex(s string) colorful.Color {
	c, err := colorful.Hex(s)
	if err != nil {
		panic(err)
	}
	return c
}

// shade darkens a base color toward black as brightness drops, in Lab space
// for perceptually even shading.
func shade(base colorful.Color, brightness float64) colorful.Color {
	if brightness < 0 {
		brightness = 0
	}
	if brightness > 1 {
		brightness = 1
	}
	return base.BlendLab(colorful.Color{R: 0, G: 0, B: 0}, 1-brightness).Clamped()
}

func toLip(c colorful.Color) lipgloss.Color { return lipgloss.Color(c.Clamped().Hex()) }

func edge(a, b, c [3]float64) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}

func min3(a, b, c float64) float64 { return math.Min(a, math.Min(b, c)) }
func max3(a, b, c float64) float64 { return math.Max(a, math.Max(b, c)) }
