package core

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / w), uint8(y * 255 / h), 120, 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestSixelSeq(t *testing.T) {
	data := testPNG(t, 80, 160)
	seq, err := SixelSeq(data, 20, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(seq, "\x1bPq\"1;1;") || !strings.HasSuffix(seq, "\x1b\\") {
		t.Fatalf("bad sixel framing: %q...%q", seq[:min(20, len(seq))], seq[max(0, len(seq)-10):])
	}
	if !strings.Contains(seq, ";2;") || !strings.Contains(seq, "!") {
		t.Fatal("sixel stream should contain palette definitions and run-length encoding")
	}
}

func TestImageProtocolFootIsSixel(t *testing.T) {
	t.Setenv("TERM", "foot")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("ANDROID_TUI_IMAGE_PROTOCOL", "")
	if got := ImageProtocol(); got != "sixel" {
		t.Fatalf("TERM=foot protocol = %q, want sixel", got)
	}
	t.Setenv("ANDROID_TUI_IMAGE_PROTOCOL", "kitty")
	if got := ImageProtocol(); got != "kitty" {
		t.Fatalf("env override ignored: %q", got)
	}
}
