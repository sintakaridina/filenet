package icon

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	"github.com/nfnt/resize"
)

//go:embed icon.png
var pngData []byte

const sourceSize = 256

// PNG returns tray icon bytes (transparent background).
func PNG() []byte {
	img := sourceImage()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return pngData
	}
	return buf.Bytes()
}

// ICO returns tray icon bytes for Windows.
func ICO() []byte {
	src := sourceImage()
	return encodeICO(src)
}

func sourceImage() image.Image {
	return renderIcon(sourceSize)
}

// renderIcon draws a crisp vector-style glyph on a transparent canvas.
func renderIcon(size int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	s := float64(size)
	stroke := math.Max(2.0, s*0.045)

	blue := color.RGBA{R: 59, G: 130, B: 246, A: 255}
	teal := color.RGBA{R: 20, G: 184, B: 166, A: 255}

	// Folder outline (stroke, not filled plate)
	strokeRoundedRect(dst, rect(s*0.16, s*0.34, s*0.84, s*0.86), s*0.11, stroke, blue)
	strokeRoundedRect(dst, rect(s*0.16, s*0.20, s*0.44, s*0.40), s*0.07, stroke, blue)
	// Connect tab to body
	stampDisk(dst, s*0.30, s*0.34, stroke*0.9, blue)
	stampDisk(dst, s*0.44, s*0.34, stroke*0.9, blue)

	// Sync glyph
	cx, cy := s*0.50, s*0.60
	dot := s * 0.045
	drawCircle(dst, cx-s*0.14, cy, dot, teal)
	drawCircle(dst, cx+s*0.14, cy, dot, teal)
	drawArcArrow(dst, cx-s*0.08, cy-s*0.16, cx+s*0.08, cy-s*0.16, teal, stroke*0.85)
	drawArcArrow(dst, cx+s*0.08, cy+s*0.16, cx-s*0.08, cy+s*0.16, teal, stroke*0.85)

	return dst
}

type frect struct{ x0, y0, x1, y1 float64 }

func rect(x0, y0, x1, y1 float64) frect { return frect{x0, y0, x1, y1} }

func strokeRoundedRect(dst *image.RGBA, r frect, radius, stroke float64, col color.RGBA) {
	outer := expandRect(r, stroke*0.55)
	fillRoundedRect(dst, outer, radius+stroke*0.4, col)
	inner := shrinkRect(r, stroke*0.55)
	clearRoundedRect(dst, inner, math.Max(1, radius-stroke*0.2))
}

func expandRect(r frect, d float64) frect {
	return frect{r.x0 - d, r.y0 - d, r.x1 + d, r.y1 + d}
}

func shrinkRect(r frect, d float64) frect {
	return frect{r.x0 + d, r.y0 + d, r.x1 - d, r.y1 - d}
}

func clearRoundedRect(dst *image.RGBA, r frect, radius float64) {
	for y := int(r.y0) - 1; y <= int(r.y1)+1; y++ {
		for x := int(r.x0) - 1; x <= int(r.x1)+1; x++ {
			if insideRoundRect(float64(x)+0.5, float64(y)+0.5, r, radius) {
				clearPixel(dst, x, y)
			}
		}
	}
}

func clearPixel(dst *image.RGBA, x, y int) {
	if !image.Pt(x, y).In(dst.Bounds()) {
		return
	}
	i := dst.PixOffset(x, y)
	dst.Pix[i+0] = 0
	dst.Pix[i+1] = 0
	dst.Pix[i+2] = 0
	dst.Pix[i+3] = 0
}

func drawRoundedRect(dst *image.RGBA, r frect, radius, thickness float64, col color.RGBA, _ float64) {
	fillRoundedRect(dst, r, radius, col)
}

func fillRoundedRect(dst *image.RGBA, r frect, radius float64, col color.RGBA) {
	for y := int(r.y0); y <= int(r.y1); y++ {
		for x := int(r.x0); x <= int(r.x1); x++ {
			if insideRoundRect(float64(x)+0.5, float64(y)+0.5, r, radius) {
				blend(dst, x, y, col)
			}
		}
	}
}

func insideRoundRect(x, y float64, r frect, radius float64) bool {
	if x < r.x0 || x > r.x1 || y < r.y0 || y > r.y1 {
		return false
	}
	corners := [4]struct{ cx, cy float64 }{
		{r.x0 + radius, r.y0 + radius},
		{r.x1 - radius, r.y0 + radius},
		{r.x0 + radius, r.y1 - radius},
		{r.x1 - radius, r.y1 - radius},
	}
	checks := [4]bool{
		x < r.x0+radius && y < r.y0+radius,
		x > r.x1-radius && y < r.y0+radius,
		x < r.x0+radius && y > r.y1-radius,
		x > r.x1-radius && y > r.y1-radius,
	}
	for i, c := range checks {
		if c {
			dx := x - corners[i].cx
			dy := y - corners[i].cy
			if dx*dx+dy*dy > radius*radius {
				return false
			}
		}
	}
	return true
}

func drawCircle(dst *image.RGBA, cx, cy, rad float64, col color.RGBA) {
	r := int(rad) + 2
	for y := int(cy) - r; y <= int(cy)+r; y++ {
		for x := int(cx) - r; x <= int(cx)+r; x++ {
			dx := float64(x)+0.5 - cx
			dy := float64(y)+0.5 - cy
			if dx*dx+dy*dy <= rad*rad {
				blend(dst, x, y, col)
			}
		}
	}
}

func drawArcArrow(dst *image.RGBA, x0, y0, x1, y1 float64, col color.RGBA, w float64) {
	steps := 48
	mx := (x0 + x1) / 2
	my := math.Min(y0, y1) - math.Abs(x1-x0)*0.35
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		px := (1-t)*(1-t)*x0 + 2*(1-t)*t*mx + t*t*x1
		py := (1-t)*(1-t)*y0 + 2*(1-t)*t*my + t*t*y1
		stampDisk(dst, px, py, w/2, col)
	}
	// arrow head at end
	angle := math.Atan2(y1-my, x1-mx)
	drawArrowHead(dst, x1, y1, angle, w*2.2, col)
}

func drawArrowHead(dst *image.RGBA, x, y, angle, size float64, col color.RGBA) {
	for _, a := range []float64{angle + 2.6, angle - 2.6} {
		x2 := x - math.Cos(a)*size
		y2 := y - math.Sin(a)*size
		steps := int(size)
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			px := x + (x2-x)*t
			py := y + (y2-y)*t
			stampDisk(dst, px, py, 1.4, col)
		}
	}
}

func stampDisk(dst *image.RGBA, cx, cy, rad float64, col color.RGBA) {
	r := int(rad) + 1
	for y := int(cy) - r; y <= int(cy)+r; y++ {
		for x := int(cx) - r; x <= int(cx)+r; x++ {
			dx := float64(x) + 0.5 - cx
			dy := float64(y) + 0.5 - cy
			if dx*dx+dy*dy <= rad*rad {
				blend(dst, x, y, col)
			}
		}
	}
}

func blend(dst *image.RGBA, x, y int, col color.RGBA) {
	if !image.Pt(x, y).In(dst.Bounds()) {
		return
	}
	i := dst.PixOffset(x, y)
	dst.Pix[i+0] = col.R
	dst.Pix[i+1] = col.G
	dst.Pix[i+2] = col.B
	dst.Pix[i+3] = col.A
}

// RenderIconForExport exposes the vector renderer for asset export.
func RenderIconForExport(size int) image.Image {
	return renderIcon(size)
}

// ICOFromImage builds a Windows .ico from any image.
func ICOFromImage(img image.Image) []byte {
	return encodeICO(img)
}

func encodeICO(img image.Image) []byte {
	type entry struct {
		w, h int
		png  []byte
	}
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var entries []entry
	for _, size := range sizes {
		resized := resize.Thumbnail(uint(size), uint(size), img, resize.Lanczos3)
		if rgba, ok := resized.(*image.RGBA); ok {
			pad := image.NewRGBA(image.Rect(0, 0, size, size))
			draw.Draw(pad, pad.Bounds(), image.Transparent, image.Point{}, draw.Src)
			off := image.Pt((size-rgba.Bounds().Dx())/2, (size-rgba.Bounds().Dy())/2)
			draw.Draw(pad, rgba.Bounds().Add(off), rgba, image.Point{}, draw.Over)
			resized = pad
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, resized); err != nil {
			continue
		}
		entries = append(entries, entry{size, size, buf.Bytes()})
	}
	if len(entries) == 0 {
		return pngData
	}

	var out bytes.Buffer
	out.Write([]byte{0, 0, 1, 0, byte(len(entries)), 0})
	dataOffset := 6 + 16*len(entries)
	for _, e := range entries {
		wb, hb := byte(e.w), byte(e.h)
		if e.w == 256 {
			wb = 0
		}
		if e.h == 256 {
			hb = 0
		}
		out.WriteByte(wb)
		out.WriteByte(hb)
		out.WriteByte(0)
		out.WriteByte(0)
		out.Write([]byte{1, 0})
		out.Write([]byte{32, 0})
		size := uint32(len(e.png))
		out.Write([]byte{byte(size), byte(size >> 8), byte(size >> 16), byte(size >> 24)})
		off := uint32(dataOffset)
		out.Write([]byte{byte(off), byte(off >> 8), byte(off >> 16), byte(off >> 24)})
		dataOffset += len(e.png)
	}
	for _, e := range entries {
		out.Write(e.png)
	}
	return out.Bytes()
}
