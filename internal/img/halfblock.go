// Package img renders cover art as half-block characters and caches downloads.
package img

import (
	"fmt"
	"image"
	"strings"
)

// HalfBlock draws m into cols×rows terminal cells. Each cell is "▀" with the
// upper pixel as foreground and the lower as background, so the image is
// sampled at cols × rows*2 pixels. crop centre-crops to the target aspect;
// otherwise the image is stretched.
func HalfBlock(m image.Image, cols, rows int, crop bool) string {
	if cols <= 0 || rows <= 0 {
		return ""
	}
	src := m.Bounds()
	if crop {
		src = cropTo(src, cols, rows*2)
	}
	px := resize(m, src, cols, rows*2)
	var b strings.Builder
	for r := range rows {
		if r > 0 {
			b.WriteByte('\n')
		}
		for c := range cols {
			t, u := px[2*r][c], px[2*r+1][c]
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", t[0], t[1], t[2], u[0], u[1], u[2])
		}
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// Placeholder is a flat grey block shown while a cover loads or when it can't.
func Placeholder(cols, rows int) string {
	if cols <= 0 || rows <= 0 {
		return ""
	}
	line := "\x1b[48;2;42;42;53m" + strings.Repeat(" ", cols) + "\x1b[0m"
	return strings.TrimSuffix(strings.Repeat(line+"\n", rows), "\n")
}

// cropTo returns the largest centred rectangle of r with aspect w:h.
func cropTo(r image.Rectangle, w, h int) image.Rectangle {
	sw, sh := r.Dx(), r.Dy()
	if sw*h > sh*w { // source too wide
		nw := sh * w / h
		x := r.Min.X + (sw-nw)/2
		return image.Rect(x, r.Min.Y, x+nw, r.Max.Y)
	}
	nh := sw * h / w
	y := r.Min.Y + (sh-nh)/2
	return image.Rect(r.Min.X, y, r.Max.X, y+nh)
}

// resize box-filters region src of m down (or up) to w×h RGB pixels.
func resize(m image.Image, src image.Rectangle, w, h int) [][][3]uint8 {
	out := make([][][3]uint8, h)
	sw, sh := src.Dx(), src.Dy()
	for y := range h {
		out[y] = make([][3]uint8, w)
		y0 := src.Min.Y + y*sh/h
		y1 := max(y0+1, src.Min.Y+(y+1)*sh/h)
		for x := range w {
			x0 := src.Min.X + x*sw/w
			x1 := max(x0+1, src.Min.X+(x+1)*sw/w)
			var r, g, b, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := m.At(sx, sy).RGBA()
					r, g, b, n = r+uint64(cr>>8), g+uint64(cg>>8), b+uint64(cb>>8), n+1
				}
			}
			out[y][x] = [3]uint8{uint8(r / n), uint8(g / n), uint8(b / n)}
		}
	}
	return out
}

// Scale returns m resized to w×h pixels (centre-cropped to that aspect when crop).
func Scale(m image.Image, w, h int, crop bool) image.Image {
	src := m.Bounds()
	if crop {
		src = cropTo(src, w, h)
	}
	px := resize(m, src, w, h)
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			p := px[y][x]
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = p[0], p[1], p[2], 255
		}
	}
	return out
}

// Image returns a loaded image, if any.
func (s *Store) Image(url string) (image.Image, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.images[url]
	return m, ok
}
