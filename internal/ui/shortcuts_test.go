package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

func runeKey(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// Overview is a scrollable list: j/k/g/G scroll it, J opens Journal, and the
// action hints (s/S/I/t) actually do something.
func TestOverviewShortcutKeys(t *testing.T) {
	m := New()
	m.sc.Emus = []core.Emu{{Name: "Pixel_9", State: "stopped"}}
	m.emuSel = 0
	m.focus = fMain
	o := m.tabs["overview"].(*overviewTab)

	if handled, _ := o.Key(m, runeKey("j")); !handled || o.scroll == 0 {
		t.Fatalf("j should scroll down, handled=%v scroll=%d", handled, o.scroll)
	}
	if handled, cmd := o.Key(m, runeKey("s")); !handled || cmd == nil {
		t.Fatalf("s should start a stopped emulator, handled=%v cmd=%v", handled, cmd != nil)
	}

	m.sc.Emus = []core.Emu{{Name: "Pixel_9", State: "running", Serial: "TEST-DEVICE-001"}}
	m.grp, m.focus = gEmu, fMain
	m.tabIdx[gEmu] = 0
	if handled, _ := o.Key(m, runeKey("J")); !handled || m.tab().id() != "journal" {
		t.Fatalf("J should open Journal, handled=%v tab=%s", handled, m.tab().id())
	}
}

// Files uses the shared j/k/g/G navigation; c is go-to-path, d deletes and n creates a folder.
func TestFilesShortcutKeys(t *testing.T) {
	m := New()
	f := newFiles().(*filesTab)
	f.rows = []row{{text: "a", d: core.FileEnt{Name: "a"}}, {text: "b", d: core.FileEnt{Name: "b"}}}
	f.sel = 1
	if handled, cmd := f.Key(m, runeKey("g")); !handled || f.sel != 0 || cmd != nil || len(m.modals) != 0 {
		t.Fatalf("g should jump to top, handled=%v sel=%d cmd=%v modals=%d", handled, f.sel, cmd != nil, len(m.modals))
	}
	if handled, _ := f.Key(m, runeKey("c")); !handled || len(m.modals) == 0 {
		t.Fatalf("c should open go-to-path, handled=%v modals=%d", handled, len(m.modals))
	}
	fh := f.Hints()
	want := map[string]bool{"n": true, "d": true, "c": true, "u": true, "P": true}
	for _, h := range fh {
		if len(h.k) == 1 {
			delete(want, h.k)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing Files hints: %v (got %+v)", want, fh)
	}
}

// Process actions must not collide with the shared j/k navigation.
func TestProcsShortcutKeys(t *testing.T) {
	m := New()
	m.sc.Emus = []core.Emu{{Name: "E", State: "running", Serial: "TEST-DEVICE-001"}}
	p := newProcs().(*procsTab)
	p.rows = []row{
		{text: "1", d: core.TopProc{PID: 1, Name: "init"}},
		{text: "2", d: core.TopProc{PID: 2, Name: "com.example.app"}},
	}
	p.sel = 1
	if handled, _ := p.Key(m, runeKey("k")); !handled || p.sel != 0 {
		t.Fatalf("k should move up, handled=%v sel=%d", handled, p.sel)
	}
	if handled, _ := p.Key(m, runeKey("j")); !handled || p.sel != 1 {
		t.Fatalf("j should move down, handled=%v sel=%d", handled, p.sel)
	}
	if handled, cmd := p.Key(m, runeKey("S")); !handled || cmd == nil {
		t.Fatalf("S should force-stop, handled=%v cmd=%v", handled, cmd != nil)
	}
}
