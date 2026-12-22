package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

func TestBoxWidths(t *testing.T) {
	for _, w := range []int{10, 30, 80} {
		b := box(sAccB.Render("Title"), []string{"short", sOK.Render("styled text that is much longer than the box can hold at small widths")}, w, 6, true, "1 of 2")
		if len(b) != 6 {
			t.Fatalf("height %d", len(b))
		}
		for i, l := range b {
			if sw(l) != w {
				t.Fatalf("w=%d line %d has width %d: %q", w, i, sw(l), l)
			}
		}
	}
}

func TestOverlayKeepsWidth(t *testing.T) {
	bg := []string{sOK.Render("0123456789abcdef"), "0123456789abcdef", "short"}
	out := overlay(bg, []string{"XX", "YY"}, 4, 0)
	if sw(out[0]) != 16 || sw(out[1]) != 16 {
		t.Fatalf("widths %d %d", sw(out[0]), sw(out[1]))
	}
	if cutLeft("héllo wörld", 6) != "wörld" {
		t.Fatalf("cutLeft: %q", cutLeft("héllo wörld", 6))
	}
}

func TestGraph(t *testing.T) {
	g := graph([]float64{0, 50, 100}, 5, 2, 100)
	if len(g) != 2 || len([]rune(g[0])) != 5 || []rune(g[0])[4] != '█' {
		t.Fatalf("graph: %q", g)
	}
}

func TestFieldsN(t *testing.T) {
	f := fieldsN("global key some value here", 3)
	if len(f) != 3 || f[2] != "some value here" {
		t.Fatalf("%q", f)
	}
}

// Every non-online state must say what is wrong and what to do about it.
func TestOfflineHelp(t *testing.T) {
	cases := []struct {
		t    target
		want []string
	}{
		{target{}, []string{"No target selected", "QR"}},
		{target{conn: &core.Conn{Serial: "X1", Model: "Pixel", State: "unauthorized"}}, []string{"unauthorized", "Allow USB debugging"}},
		{target{conn: &core.Conn{Serial: "X1", Model: "Pixel", State: "offline"}}, []string{"offline", "kill-server"}},
		{target{conn: &core.Conn{Serial: "192.0.2.5:5555", State: "saved"}}, []string{"saved connection", "Enter"}},
		{target{emu: &core.Emu{Name: "Pixel_9", State: "stopped"}}, []string{"Pixel_9 is stopped", "cold boot"}},
		{target{emu: &core.Emu{Name: "Pixel_9", State: "booting"}}, []string{"booting", "finishes starting"}},
	}
	if txt := strings.Join(offlineHelp(target{}, false), "\n"); !strings.Contains(txt, "adb was not found") || !strings.Contains(txt, "brew install android-platform-tools") {
		t.Errorf("missing adb hint:\n%s", txt)
	}
	for _, c := range cases {
		txt := strings.Join(offlineHelp(c.t, true), "\n")
		for _, w := range c.want {
			if !strings.Contains(txt, w) {
				t.Errorf("%v: missing %q in:\n%s", c.t.state(), w, txt)
			}
		}
	}
}

// Guidance must point at the current keys: one device list, snapshots on 2, the command bar on :
func TestGuidanceMatchesKeys(t *testing.T) {
	for _, tc := range []target{{}, {conn: &core.Conn{Serial: "X1", State: "saved"}}} {
		txt := strings.Join(offlineHelp(tc, true), "\n")
		if strings.Contains(txt, "press 2") || strings.Contains(txt, "2 to pick") {
			t.Fatalf("stale key guidance:\n%s", txt)
		}
	}
	if !strings.Contains(strings.Join(offlineHelp(target{conn: &core.Conn{Serial: "X1", State: "saved"}}, true), "\n"), "devices panel") {
		t.Fatal("saved connection guidance should point at the devices panel")
	}
	if !strings.Contains(introText, "command bar") {
		t.Fatal("intro should mention the : command bar")
	}
}

func TestThemes(t *testing.T) {
	defer ApplyTheme("default")
	for _, name := range []string{"default", "contrast", "mono", "bogus"} {
		ApplyTheme(name)
		if sty("okb").Render("x") == "" || sty("dim").Render("y") == "" {
			t.Fatalf("%s: style renders empty", name)
		}
	}
	t.Setenv("NO_COLOR", "1")
	t.Setenv("ANDROID_TUI_THEME", "")
	if themeFromEnv("contrast") != "mono" {
		t.Fatal("NO_COLOR should select mono")
	}
	t.Setenv("ANDROID_TUI_THEME", "contrast")
	if themeFromEnv("default") != "contrast" {
		t.Fatal("ANDROID_TUI_THEME must win")
	}
}

func TestTypedConfirm(t *testing.T) {
	ran := false
	c := &typedConfirmModal{msg: "Wipe?", word: "wipe", yes: func(m *Model) tea.Cmd { ran = true; return nil }}
	key := func(s string) tea.KeyMsg {
		switch s {
		case "enter":
			return tea.KeyMsg{Type: tea.KeyEnter}
		case "backspace":
			return tea.KeyMsg{Type: tea.KeyBackspace}
		case "esc":
			return tea.KeyMsg{Type: tea.KeyEsc}
		}
		return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
	}
	for _, s := range []string{"w", "i"} {
		c.update(nil, key(s))
	}
	if closed, _ := c.update(nil, key("enter")); closed {
		t.Fatal("Enter must not confirm before the word is typed")
	}
	c.update(nil, key("backspace"))
	for _, s := range []string{"i", "p", "e"} { // "wipe" with an extra char typed then fixed
		c.update(nil, key(s))
	}
	c.update(nil, key("backspace"))
	if closed, _ := c.update(nil, key("enter")); closed {
		t.Fatal("'wip' is not the word")
	}
	c.update(nil, key("e"))
	closed, then := c.update(nil, key("enter"))
	if !closed || then == nil {
		t.Fatal("typing the word then Enter must confirm")
	}
	then(nil)
	if !ran {
		t.Fatal("confirm callback not run")
	}
	d := &typedConfirmModal{word: "wipe", yes: func(m *Model) tea.Cmd { return nil }}
	if closed, then := d.update(nil, key("esc")); !closed || then != nil {
		t.Fatal("Esc must cancel without running")
	}
	if got := strings.Join(c.view(80, 24), "\n"); !strings.Contains(got, "WIPE") {
		t.Fatalf("view should name the word: %s", got)
	}
}

// Narrow terminals show one column at a time; wide ones show both.
func TestNarrowLayout(t *testing.T) {
	m := New()
	m.w, m.h = 80, 30
	m.focus = fDev
	if L := m.layout(); L["main"].w != 0 || L["dev"].w != 80 {
		t.Fatalf("narrow + list focus: want lists only, got %+v", L)
	}
	m.focus = fMain
	if L := m.layout(); L["main"].w != 80 || L["dev"].w != 0 {
		t.Fatalf("narrow + main focus: want main only, got %+v", L)
	}
	m.w = 140
	if L := m.layout(); L["main"].w == 0 || L["dev"].w == 0 {
		t.Fatalf("wide: want both columns, got %+v", L)
	}
}

func TestRoomOrder(t *testing.T) {
	m := New()
	want := [][]string{
		{"overview", "props", "system", "diff"},
		{"apps", "procs", "files", "screen"},
		{"tweaks", "debloat", "control", "journal"},
		{"logcat", "shell", "tools"},
		{"avd", "images", "connect"},
	}
	if len(m.rooms) != len(want) {
		t.Fatalf("rooms: %d", len(m.rooms))
	}
	for i, r := range m.rooms {
		if strings.Join(r.ids, ",") != strings.Join(want[i], ",") {
			t.Fatalf("room %d: %v want %v", i, r.ids, want[i])
		}
	}
}

func TestHelpCoversEveryHint(t *testing.T) {
	m := New()
	help := strings.Join(m.helpLines(), "\n")
	for _, room := range m.rooms {
		if !strings.Contains(help, room.name) {
			t.Fatalf("help misses room %q", room.name)
		}
	}
	for _, tb := range m.tabs {
		for _, h := range tb.Hints() {
			for _, k := range strings.Split(h.k, "/") {
				if k = strings.TrimSpace(k); k != "" && !strings.Contains(help, k) {
					t.Fatalf("%s: help misses key %q", tb.id(), k)
				}
			}
		}
	}
}

// A plan modal applies only on Enter.
func TestPlanModalApplies(t *testing.T) {
	m := New()
	ran := false
	line := core.PlanLine{Command: "settings put global x 1", Current: "0", Next: "1", Exists: true, Reversible: true}
	m.plan("probe", []core.PlanLine{line}, func(m *Model) tea.Cmd { ran = true; return nil })
	if len(m.modals) != 1 {
		t.Fatalf("modals: %d", len(m.modals))
	}
	m.modalMsg(tea.KeyMsg{Type: tea.KeyEsc})
	if ran || len(m.modals) != 0 {
		t.Fatal("Esc must cancel without running")
	}
	m.plan("probe", []core.PlanLine{line}, func(m *Model) tea.Cmd { ran = true; return nil })
	m.modalMsg(tea.KeyMsg{Type: tea.KeyEnter})
	if !ran {
		t.Fatal("Enter must run the planned change")
	}
}

// Activating a non-safe tweak builds its plan off the UI goroutine, then shows it instead of applying.
func TestTweakActivateShowsPlan(t *testing.T) {
	old := core.Exec
	core.Exec = func(serial, script string, root bool) core.Res { return core.Res{} }
	defer func() { core.Exec = old }()
	m := New()
	m.sc.Emus = []core.Emu{{Name: "E", State: "running", Serial: "TEST-DEVICE-001"}}
	m.devSel = 0
	m.profiles["TEST-DEVICE-001"] = &core.Profile{Serial: "TEST-DEVICE-001", Installed: map[string]bool{}}
	tw := newTweaks().(*tweaksTab)
	tw.items = []twRow{{CatalogTweak: core.CatalogTweak{OK: true, Tweak: core.Tweak{ID: "x", Title: "Risky thing", Risk: "caution",
		Ops: []core.Op{{Kind: "setting", NS: "global", Key: "k", On: "1"}}}}}}
	tw.rows = []row{{text: "Risky thing", d: 0}}
	tw.sel = 0
	_, cmd := tw.Key(m, runeKey("enter"))
	if cmd == nil || len(m.modals) != 0 {
		t.Fatalf("the plan must be built in the background: cmd=%v modals=%d", cmd != nil, len(m.modals))
	}
	m.Update(cmd())
	if len(m.modals) != 1 {
		t.Fatalf("modals: %d", len(m.modals))
	}
	if _, ok := m.modals[0].(*planModal); !ok {
		t.Fatalf("modal: %T", m.modals[0])
	}
}

// A device that disappears while a plan is open must be reported, not dereferenced.
func TestPlanSurvivesDeviceDisappearing(t *testing.T) {
	old := core.Exec
	core.Exec = func(serial, script string, root bool) core.Res { return core.Res{} }
	defer func() { core.Exec = old }()
	m := New()
	m.sc.Emus = []core.Emu{{Name: "E", State: "running", Serial: "TEST-DEVICE-001"}}
	m.devSel = 0
	m.profiles["TEST-DEVICE-001"] = &core.Profile{Serial: "TEST-DEVICE-001"}
	tw := newTweaks().(*tweaksTab)
	tw.items = []twRow{{CatalogTweak: core.CatalogTweak{OK: true, Tweak: core.Tweak{ID: "x", Title: "Risky thing", Risk: "caution",
		Ops: []core.Op{{Kind: "setting", NS: "global", Key: "k", On: "1"}}}}}}
	tw.rows = []row{{text: "Risky thing", d: 0}}
	tw.sel = 0
	_, cmd := tw.Key(m, runeKey("enter"))
	m.Update(cmd())                       // the plan modal
	delete(m.profiles, "TEST-DEVICE-001") // unplugged while the plan is open
	if cmd := m.modalMsg(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		m.Update(cmd()) // the apply job must not panic on the missing profile
	}
	if !strings.Contains(m.toast, "disappeared") {
		t.Fatalf("expected a device-gone report, toast %q", m.toast)
	}

	// the marked batch has the same guard
	m.profiles["TEST-DEVICE-001"] = &core.Profile{Serial: "TEST-DEVICE-001"}
	tw.marks["x"] = true
	_, _ = tw.Key(m, runeKey("A")) // only the pushed confirmation matters here
	delete(m.profiles, "TEST-DEVICE-001")
	if cmd := m.modalMsg(tea.KeyMsg{Type: tea.KeyEnter}); cmd != nil {
		m.Update(cmd())
	}
	if !strings.Contains(m.toast, "disappeared") {
		t.Fatalf("batch: expected a device-gone report, toast %q", m.toast)
	}
}

// A plan taller than the screen scrolls instead of losing its footer and lines.
func TestPlanModalScrolls(t *testing.T) {
	m := New()
	var lines []core.PlanLine
	for i := 0; i < 30; i++ {
		lines = append(lines, core.PlanLine{Command: fmt.Sprintf("settings put global k%d %d", i, i), Current: "0", Next: "1", Exists: true, Reversible: true})
	}
	m.plan("long", lines, nil)
	out := m.modals[0].view(80, 14)
	if len(out) > 14 {
		t.Fatalf("plan taller than the terminal: %d lines", len(out))
	}
	before := strings.Join(out, "\n")
	m.modalMsg(tea.KeyMsg{Type: tea.KeyPgDown})
	m.modalMsg(tea.KeyMsg{Type: tea.KeyPgDown})
	after := strings.Join(m.modals[0].view(80, 14), "\n")
	if after == before {
		t.Fatal("PgDn must scroll the plan")
	}
	if !strings.Contains(after, "Enter applies") {
		t.Fatalf("footer must stay visible:\n%s", after)
	}
}

func TestUnifiedDeviceSelection(t *testing.T) {
	m := New()
	m.sc.Emus = []core.Emu{{Name: "E1", State: "stopped"}}
	m.sc.Conns = []core.Conn{{Serial: "192.0.2.5:5555", State: "device"}}
	if got := len(m.devices()); got != 2 {
		t.Fatalf("devices: %d", got)
	}
	m.devSel = 0
	if m.tgt().name() != "E1" {
		t.Fatalf("first target: %q", m.tgt().name())
	}
	m.devSel = 1
	if m.tgt().serial() != "192.0.2.5:5555" {
		t.Fatalf("second target: %q", m.tgt().serial())
	}
	m.devSel = 99 // clamps instead of panicking
	if !m.tgt().valid() {
		t.Fatal("clamped selection should still be valid")
	}
	if !m.selectDevice("192.0.2.5:5555") || m.tgt().serial() != "192.0.2.5:5555" {
		t.Fatal("selectDevice by serial")
	}
	m.sc = core.Scan{} // no devices: an invalid target and keys that never panic
	m.devSel = 0
	if m.tgt().valid() {
		t.Fatal("empty scan: invalid target expected")
	}
	m.handleKey(runeKey("j"))
}

// Pickers must confirm on Enter. (A mis-grouped boolean here once made Enter a silent no-op in most pickers.)
func TestChooseModalEnter(t *testing.T) {
	enter, down := tea.KeyMsg{Type: tea.KeyEnter}, tea.KeyMsg{Type: tea.KeyDown}
	picked := -1
	c := &chooseModal{items: []item{{text: "alpha"}, {text: "beta"}}, flt: newEdit(""), marks: map[int]bool{},
		pick: func(m *Model, i int) tea.Cmd { picked = i; return nil }}
	c.update(nil, down)
	closed, then := c.update(nil, enter)
	if !closed || then == nil {
		t.Fatal("Enter on a non-empty single-select list must choose")
	}
	then(nil)
	if picked != 1 {
		t.Fatalf("picked %d, want 1", picked)
	}

	empty := &chooseModal{flt: newEdit(""), marks: map[int]bool{}, pick: func(*Model, int) tea.Cmd { t.Fatal("picked from an empty list"); return nil }}
	if closed, _ := empty.update(nil, enter); closed {
		t.Fatal("Enter on an empty list must not close it")
	}

	multi := &chooseModal{multi: true, allowEmpty: true, flt: newEdit(""), marks: map[int]bool{}, picks: func(*Model, []int) tea.Cmd { return nil }}
	if closed, then := multi.update(nil, enter); !closed || then == nil {
		t.Fatal("multi-select with allowEmpty must accept an empty selection")
	}
}
