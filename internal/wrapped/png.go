package wrapped

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

var (
	fontOnce    sync.Once
	fReg, fBold *opentype.Font
	faceMu      sync.Mutex
	faceCache   = map[faceKey]font.Face{}
)

type faceKey struct {
	bold bool
	size float64
}

func face(bold bool, size float64) font.Face {
	fontOnce.Do(func() {
		fReg, _ = opentype.Parse(goregular.TTF)
		fBold, _ = opentype.Parse(gobold.TTF)
	})
	faceMu.Lock()
	defer faceMu.Unlock()
	k := faceKey{bold, size}
	if f, ok := faceCache[k]; ok {
		return f
	}
	src := fReg
	if bold {
		src = fBold
	}
	f, _ := opentype.NewFace(src, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	faceCache[k] = f
	return f
}

// measure returns the pixel width of text in the built-in Go font.
func measure(text string, size float64, bold bool, spacing float64) float64 {
	f := face(bold, size)
	w := float64(font.MeasureString(f, text)) / 64
	return w + spacing*float64(len([]rune(text)))
}

func parseHex(h string) color.RGBA {
	v, _ := strconv.ParseUint(strings.TrimPrefix(h, "#"), 16, 32)
	return rgb(uint32(v))
}

func blend(dst *image.RGBA, x, y int, c color.RGBA, a float64) {
	if x < 0 || y < 0 || x >= dst.Rect.Dx() || y >= dst.Rect.Dy() || a <= 0 {
		return
	}
	if a > 1 {
		a = 1
	}
	i := dst.PixOffset(x, y)
	p := dst.Pix[i : i+4]
	p[0] = uint8(float64(p[0])*(1-a) + float64(c.R)*a + .5)
	p[1] = uint8(float64(p[1])*(1-a) + float64(c.G)*a + .5)
	p[2] = uint8(float64(p[2])*(1-a) + float64(c.B)*a + .5)
	p[3] = 255
}

func lerp(a, b color.RGBA, t float64) color.RGBA {
	f := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t + .5) }
	return color.RGBA{f(a.R, b.R), f(a.G, b.G), f(a.B, b.B), 255}
}

// roundedBar draws one solid bar. Its strength is a mix of the bar color into the background, fully opaque.
func roundedBar(dst *image.RGBA, o barOp, bg, bar color.RGBA, r float64) {
	col := lerp(bg, bar, o.Alpha)
	for y := o.Y; y < o.Y+o.H; y++ {
		for x := o.X; x < o.X+o.W; x++ {
			// signed distance to the rounded rectangle, for smooth corners
			px, py := float64(x)+.5-float64(o.X)-float64(o.W)/2, float64(y)+.5-float64(o.Y)-float64(o.H)/2
			qx, qy := math.Abs(px)-(float64(o.W)/2-r), math.Abs(py)-(float64(o.H)/2-r)
			d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
			cov := math.Min(math.Max(.5-d, 0), 1)
			blend(dst, x, y, col, cov)
		}
	}
}

// drawText draws runs at (x, baseline y) onto dst using each run's colour.
func drawText(dst draw.Image, o textOp, col func(run) color.Color) {
	x := fixed.I(o.X)
	for _, r := range o.Runs {
		bold := o.Bold || r.Bold
		f := face(bold, o.Size)
		d := &font.Drawer{Dst: dst, Src: image.NewUniform(col(r)), Face: f}
		for _, ch := range r.Text {
			d.Dot = fixed.Point26_6{X: x, Y: fixed.I(o.Y)}
			d.DrawString(string(ch))
			adv, _ := f.GlyphAdvance(ch)
			x += adv + fixed.Int26_6(o.Spacing*64)
		}
	}
}

// Render draws the card as an image.
func Render(s Stats, t Theme) *image.RGBA {
	l := buildLayout(s, t)
	img := image.NewRGBA(image.Rect(0, 0, CardW, CardH))
	draw.Draw(img, img.Bounds(), image.NewUniform(t.BG), image.Point{}, draw.Src)
	for _, b := range l.Bars {
		roundedBar(img, b, t.BG, t.Bar, 6)
	}
	for _, o := range l.Texts {
		drawText(img, o, func(r run) color.Color { return parseHex(r.Col) })
	}
	return img
}

// PNG writes the card as a 1080x1920 PNG.
func PNG(w io.Writer, s Stats, t Theme) error {
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(w, Render(s, t))
}
