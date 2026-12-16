package core

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"strings"
)

// RenderHalfBlocks draws a PNG with truecolor half-block characters (works in any modern terminal).
// The result fits within cols × rows terminal cells and keeps the aspect ratio.
func RenderHalfBlocks(data []byte, cols, rows int) ([]string, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	iw, ih := b.Dx(), b.Dy()
	if iw == 0 || ih == 0 || cols < 2 || rows < 1 {
		return nil, fmt.Errorf("nothing to draw")
	}
	sx, sy := float64(cols)/float64(iw), float64(rows*2)/float64(ih)
	sc := sx
	if sy < sc {
		sc = sy
	}
	tw, th := max(1, int(float64(iw)*sc)), max(2, int(float64(ih)*sc))
	th -= th % 2
	px := func(x, y int) (uint8, uint8, uint8) {
		// box-average a few samples across the source footprint of this target pixel
		x0, x1 := x*iw/tw, max(x*iw/tw+1, (x+1)*iw/tw)
		y0, y1 := y*ih/th, max(y*ih/th+1, (y+1)*ih/th)
		var r, g, bl, n uint32
		stepx, stepy := max(1, (x1-x0)/3), max(1, (y1-y0)/3)
		for yy := y0; yy < y1 && yy < ih; yy += stepy {
			for xx := x0; xx < x1 && xx < iw; xx += stepx {
				cr, cg, cb, _ := img.At(b.Min.X+xx, b.Min.Y+yy).RGBA()
				r, g, bl, n = r+cr>>8, g+cg>>8, bl+cb>>8, n+1
			}
		}
		if n == 0 {
			return 0, 0, 0
		}
		return uint8(r / n), uint8(g / n), uint8(bl / n)
	}
	var out []string
	for y := 0; y+1 < th; y += 2 {
		var sb strings.Builder
		for x := 0; x < tw; x++ {
			r1, g1, b1 := px(x, y)
			r2, g2, b2 := px(x, y+1)
			fmt.Fprintf(&sb, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀", r1, g1, b1, r2, g2, b2)
		}
		sb.WriteString("\x1b[0m")
		out = append(out, sb.String())
	}
	return out, nil
}

// ImageSize returns the PNG's pixel dimensions.
func ImageSize(data []byte) (int, int) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

// ImageProtocol picks the best way to show a full-resolution image in this terminal.
func ImageProtocol() string {
	if p := strings.ToLower(strings.TrimSpace(os.Getenv("ANDROID_TUI_IMAGE_PROTOCOL"))); p != "" && p != "auto" {
		switch p {
		case "kitty", "chafa", "sixel", "blocks":
			return p
		}
	}
	term, prog := strings.ToLower(os.Getenv("TERM")), strings.ToLower(os.Getenv("TERM_PROGRAM"))
	switch {
	case os.Getenv("KITTY_WINDOW_ID") != "" || strings.Contains(term, "kitty") || strings.Contains(term, "ghostty") ||
		prog == "ghostty" || prog == "wezterm" || os.Getenv("GHOSTTY_RESOURCES_DIR") != "":
		return "kitty"
	case strings.Contains(term, "foot") || strings.Contains(term, "mlterm") || strings.Contains(term, "contour") || prog == "foot":
		return "sixel"
	case Which("chafa"):
		return "chafa"
	case Which("img2sixel"):
		return "sixel"
	}
	return "blocks"
}

var cubeLevels = [6]uint8{0, 51, 102, 153, 204, 255}

// sixelIndex quantizes one RGB pixel to the 6×6×6 colour cube plus 24 grays.
func sixelIndex(r, g, b uint8) uint8 {
	cube := func(v uint8) (int, uint8) {
		i := (int(v)*5 + 127) / 255
		return i, cubeLevels[i]
	}
	ri, cr := cube(r)
	gi, cg := cube(g)
	bi, cb := cube(b)
	cubeErr := sqDiff(r, cr) + sqDiff(g, cg) + sqDiff(b, cb)
	avg := (int(r) + int(g) + int(b)) / 3
	gv := (avg*23 + 127) / 255
	gr := uint8((gv*255 + 11) / 23)
	grayErr := sqDiff(r, gr) + sqDiff(g, gr) + sqDiff(b, gr)
	if grayErr < cubeErr {
		return uint8(216 + gv)
	}
	return uint8(ri*36 + gi*6 + bi)
}

func sqDiff(a, b uint8) int { d := int(a) - int(b); return d * d }

func sixelPalette(idx uint8) (uint8, uint8, uint8) {
	if int(idx) < 216 {
		n := int(idx)
		return cubeLevels[n/36], cubeLevels[(n/6)%6], cubeLevels[n%6]
	}
	v := uint8((int(idx-216)*255 + 11) / 23)
	return v, v, v
}

func sampleRGB(img image.Image, b image.Rectangle, x, y, tw, th, iw, ih int) (uint8, uint8, uint8) {
	x0, x1 := x*iw/tw, max(x*iw/tw+1, (x+1)*iw/tw)
	y0, y1 := y*ih/th, max(y*ih/th+1, (y+1)*ih/th)
	stepx, stepy := max(1, (x1-x0)/3), max(1, (y1-y0)/3)
	var r, g, bl, n uint32
	for yy := y0; yy < y1 && yy < ih; yy += stepy {
		for xx := x0; xx < x1 && xx < iw; xx += stepx {
			cr, cg, cb, _ := img.At(b.Min.X+xx, b.Min.Y+yy).RGBA()
			r, g, bl, n = r+cr>>8, g+cg>>8, bl+cb>>8, n+1
		}
	}
	if n == 0 {
		return 0, 0, 0
	}
	return uint8(r / n), uint8(g / n), uint8(bl / n)
}

// SixelSeq renders a PNG as a Sixel image sized for a terminal area of cols × rows cells.
// It uses the built-in 240-colour palette so it works in foot/xterm/mlterm without img2sixel.
func SixelSeq(data []byte, cols, rows int) (string, error) {
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	b := img.Bounds()
	iw, ih := b.Dx(), b.Dy()
	if iw == 0 || ih == 0 || cols < 2 || rows < 1 {
		return "", fmt.Errorf("nothing to draw")
	}
	maxW, maxH := cols*8, rows*16
	sc := min(float64(maxW)/float64(iw), float64(maxH)/float64(ih))
	tw, th := max(1, int(float64(iw)*sc+0.5)), max(1, int(float64(ih)*sc+0.5))
	grid := make([]uint8, tw*th)
	var used [240]bool
	for y := 0; y < th; y++ {
		for x := 0; x < tw; x++ {
			r, g, bl := sampleRGB(img, b, x, y, tw, th, iw, ih)
			idx := sixelIndex(r, g, bl)
			grid[y*tw+x] = idx
			used[idx] = true
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "\x1bPq\"1;1;%d;%d", tw, th)
	for i := 0; i < 240; i++ {
		if !used[i] {
			continue
		}
		r, g, bl := sixelPalette(uint8(i))
		fmt.Fprintf(&sb, "#%d;2;%d;%d;%d", i, (int(r)*100+127)/255, (int(g)*100+127)/255, (int(bl)*100+127)/255)
	}
	for band := 0; band*6 < th; band++ {
		var present [240]bool
		var order []int
		for y := band * 6; y < min(th, band*6+6); y++ {
			for x := 0; x < tw; x++ {
				c := int(grid[y*tw+x])
				if !present[c] {
					present[c] = true
					order = append(order, c)
				}
			}
		}
		sort.Ints(order)
		for _, c := range order {
			fmt.Fprintf(&sb, "#%d", c)
			runChar, runLen := byte(0), 0
			flushRun := func() {
				if runLen == 0 {
					return
				}
				if runLen >= 4 {
					fmt.Fprintf(&sb, "!%d%c", runLen, runChar)
				} else {
					sb.WriteString(strings.Repeat(string(runChar), runLen))
				}
			}
			for x := 0; x < tw; x++ {
				var bits uint8
				for k := 0; k < 6; k++ {
					y := band*6 + k
					if y < th && int(grid[y*tw+x]) == c {
						bits |= 1 << uint(k)
					}
				}
				ch := byte('?') + bits
				if ch == runChar {
					runLen++
				} else {
					flushRun()
					runChar, runLen = ch, 1
				}
			}
			flushRun()
		}
		if (band+1)*6 < th {
			sb.WriteByte('-')
		}
	}
	sb.WriteString("\x1b\\")
	return sb.String(), nil
}

// KittySeq builds the Kitty graphics-protocol escape sequence for a PNG (direct transmission, chunked).
func KittySeq(data []byte, cols, rows int) string {
	enc := base64.StdEncoding.EncodeToString(data)
	var sb strings.Builder
	for i := 0; i < len(enc); i += 4096 {
		end := min(i+4096, len(enc))
		more := 1
		if end == len(enc) {
			more = 0
		}
		if i == 0 {
			fmt.Fprintf(&sb, "\x1b_Ga=T,f=100,c=%d,r=%d,m=%d;%s\x1b\\", cols, rows, more, enc[i:end])
		} else {
			fmt.Fprintf(&sb, "\x1b_Gm=%d;%s\x1b\\", more, enc[i:end])
		}
	}
	return sb.String()
}
