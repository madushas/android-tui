package ui

import (
	"strings"
	"testing"

	"github.com/madushas/android-tui/internal/core"
)

// The header is the device context line and every panel starts below it.
func TestHeaderBarAndLayout(t *testing.T) {
	m := New()
	m.w, m.h = 140, 40
	m.sc.Emus = []core.Emu{{Name: "Pixel_9", State: "running", Serial: "TEST-DEVICE-001"}}
	h := m.headerBar(140)
	for _, want := range []string{"Pixel_9", "running", "TEST-DEVICE-001"} {
		if !strings.Contains(h, want) {
			t.Fatalf("header %q missing %q", h, want)
		}
	}
	L := m.layout()
	if L["dev"].y != 1 || L["main"].y != 1 {
		t.Fatalf("panels must start below the header: %+v", L)
	}
	total := L["dev"].h + L["snap"].h + L["host"].h
	if total > m.h-2 {
		t.Fatalf("left column %d > %d", total, m.h-2)
	}
	m.sc = core.Scan{} // nothing selected: the header says so instead of rendering blanks
	if h := m.headerBar(140); !strings.Contains(h, "no device") {
		t.Fatalf("empty header: %q", h)
	}
}

// Pane titles and hints name the keys that actually work.
func TestPaneTitlesMatchKeys(t *testing.T) {
	m := New()
	m.w, m.h = 140, 40
	if got := strings.Join(m.panelSnaps(rect{0, 0, 40, 8}), "\n"); !strings.Contains(got, "[2] AVD snapshots") {
		t.Fatalf("snapshot pane title should name key 2: %q", got)
	}
	if got := strings.Join(m.panelMain(rect{42, 1, 98, 30}), "\n"); !strings.Contains(got, "{ } room") {
		t.Fatalf("main panel hint should say room: %q", got)
	}
}

// The activity rail is a wide-terminal right column, toggled with L and hidden when narrow.
func TestActivityRail(t *testing.T) {
	m := New()
	m.w, m.h = 140, 40
	if L := m.layout(); L["activity"].w == 0 {
		t.Fatalf("wide terminal: activity rail expected, got %+v", L)
	}
	m.handleKey(runeKey("L")) // toggle
	if L := m.layout(); L["activity"].w != 0 {
		t.Fatalf("toggled off: %+v", L)
	}
	m.handleKey(runeKey("L"))
	m.w = 100 // too narrow: the rail hides instead of squeezing the workspace
	if L := m.layout(); L["activity"].w != 0 {
		t.Fatalf("narrow: %+v", L)
	}
}
