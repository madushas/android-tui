# Cockpit shell and safety rails Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Turn android-tui's mode/tab matrix into a device-centric cockpit (one device list, four rooms, header bar, activity rail, command bar) and add the safety rails (plan previews, timeline revert-to-point, AVD path containment).

**Architecture:** Keep the existing `core` engine and Bubble Tea front end. Collapse the two workspace groups (`gEmu`/`gConn`) into one workspace with one tab index, remap the existing tab contents into rooms, then add the new chrome (header, activity rail, command bar) around the unchanged tab implementations. Safety features reuse the journal and the op read/write engine.

**Tech Stack:** Go 1.22 (per `go.mod`), Bubble Tea v1.2.4, lipgloss, the in-tree QR encoder. No new dependencies.

**Spec:** `docs/superpowers/specs/2026-12-22-android-tui-cockpit-design.md`

## Global Constraints

- `go.mod` stays at `go 1.22`; no new dependencies.
- Files ≤ 600 lines, functions ≤ 100 lines (`make size-check`).
- `gofmt -l main.go internal` empty; `go vet ./...` clean; `go test -race ./...` green.
- Device-supplied text never becomes a local path without `SafeName`/`JoinWithin`.
- Fixtures use reserved values (`TEST-DEVICE-001`, `192.0.2.x`); no real serials, IPs or device dumps (`make privacy-check`).
- Linux and macOS only (ADR 0004). The UI must not panic at 60×14 (minimum guarded size), and every list index is clamped.
- One conventional commit per task; every commit leaves the tree green.
- Keep CLI behavior and existing key bindings working unless the task says otherwise.

## Review Focus

- Terminal sizes from 60×14 to 240×70: no negative widths, no overlapping panels, no panic.
- No target selected, or a device unplugged mid-action: no nil profile/target dereference.
- Selection index versus list contents: moving, filtering and reloading never index past the end.
- Background scan results arriving while a modal is open: no stale-index panic.
- `m.tabs` type assertions: every tab id used with `.(*xTab)` must exist after the room remap.

---

## File Structure

**New files**
- `internal/ui/command.go` - the command bar (input, completion, execution).
- `internal/ui/plan.go` - the plan preview modal.
- `internal/core/avd_path.go` - AVD directory containment checks.
- `internal/core/plan.go` - the op plan model (`PlanOp`).
- `internal/core/avd_path_test.go`, `internal/core/plan_test.go`, `internal/ui/command_test.go`, `internal/ui/layout_test.go`.

**Major modifications**
- `internal/ui/model_types.go` - `focusT`, `Model` fields (workspace, activity rail, command bar).
- `internal/ui/model.go` - `New()`, `applyScan`, `checkSelect`, `tick`.
- `internal/ui/model_nav.go` - single workspace navigation.
- `internal/ui/keys.go` - merged device keys, room keys, `L`, `:`, help generation.
- `internal/ui/view.go` - devices panel, header bar, activity rail, command bar rendering.
- `internal/ui/tab_journal.go`, `internal/core/journal.go` - timeline grouping and revert-to-point.
- `internal/ui/tab_tweaks.go`, `internal/ui/tab_debloat.go` - plan preview integration.
- `internal/core/avd_edit.go` - use the containment check in delete/rename/clone/wipe.
- `scripts/dev/smoke.sh`, `README.md` - new key sequence and documented keys.

---

### Task 1: One device list, one workspace

**Files:**
- Modify: `internal/ui/model_types.go` (`focusT`, `groupT`, `Model`), `internal/ui/model.go`, `internal/ui/model_nav.go`, `internal/ui/keys.go`, `internal/ui/view.go`, `internal/ui/tab_connect.go`, `internal/ui/actions_table.go`
- Modify: `internal/ui/shortcuts_test.go`, `internal/ui/ui_test.go`
- Test: `internal/ui/ui_test.go`

**Interfaces:**
- Consumes: existing `target`, `core.Scan`, `core.Emu`, `core.Conn`.
- Produces: `focusT` values `fDev`, `fSnap`, `fMain`; `func (m *Model) devices() []target`; `func (m *Model) selectDevice(serial string) bool`; `Model` fields `devSel, devTop int`, `tabIdx int`, `modes []modeT`, `order []string`, `lastTab []int` (replacing `grp`, `emuSel`, `connSel`, `emuTop`, `connTop`, the `[2]` arrays and `groupT`/`gEmu`/`gConn`).

- [ ] **Step 1: Write the failing test** in `internal/ui/ui_test.go`:

```go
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
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestUnifiedDeviceSelection -count=1`
Expected: FAIL - `m.devices`/`m.devSel`/`m.selectDevice` undefined.

- [ ] **Step 3: Implement the unified workspace**

Remove `groupT`, `gEmu`, `gConn`; reduce `focusT` to `fDev`, `fSnap`, `fMain`. In `model_types.go` change the `[2]` fields to single values and add `devSel, devTop`. In `model_nav.go`:

```go
// devices returns the selectable targets in display order: emulators, then adb connections.
func (m *Model) devices() []target
// tgt returns the selected target, or the zero target when nothing is selected.
func (m *Model) tgt() target
// selectDevice moves the selection to the device with this serial (or AVD name); false if absent.
func (m *Model) selectDevice(serial string) bool
```

Update every usage found by `grep -rn 'gEmu\|gConn\|\.grp\|tabIdx' internal/ui` (32 sites in 8 files): merge `keyEmu`/`keyConn` into `keyDev`, merge `panelEmus`/`panelConns` into one `panelDevices` box (emulators first, then connections, no separate boxes), update `cycle`, `setFocus`, mouse row mapping, `bar()` hints, `devMenu` (use `selectDevice`), and `openContextAtSelection`. Update the tests that referenced `gEmu`/`fEmu`/`tabIdx[...]`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go build ./... && go vet ./... && go test -race ./internal/ui/ -count=1`
Expected: PASS (all existing UI tests updated and green).

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "refactor(ui): one device list and one workspace"
```

---

### Task 2: Rooms

**Files:**
- Modify: `internal/ui/model.go` (`New`), `internal/ui/model_types.go`, `internal/ui/model_nav.go`, `internal/ui/keys.go`, `internal/ui/intro.go`, `internal/ui/tabs.go`
- Test: `internal/ui/ui_test.go`

**Interfaces:**
- Consumes: Task 1's single workspace.
- Produces: the room list (`Monitor`, `Manage`, `Optimize`, `Tools`, `Host`) in `Model.modes`; the vocabulary rename `modeT → roomT`, `modeRange → roomRange`, `switchMode → switchRoom`, `selectMode → selectRoom`, `clickMode → clickRoom`, `Model.modes → Model.rooms`.

- [ ] **Step 1: Write the failing test** in `internal/ui/ui_test.go`:

```go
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
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestRoomOrder -count=1`
Expected: FAIL - `m.rooms` undefined and the current order differs.

- [ ] **Step 3: Implement the rooms**

In `New()` register exactly the five rooms above (each ≤ 5 tabs). Keep `m.tabs` keyed by the same ids. Do the mechanical rename (`modeT` → `roomT`, etc.) with `gopls rename` or a careful `grep -l ... | xargs sed`; keep `{ }`/`[ ]` behavior. Update `introText` and any user-facing "mode" wording to "room". Default to room 0 (`Monitor`) on start; `lastTab` still remembers the tab per room.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go vet ./... && go test -race ./internal/ui/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "feat(ui): organize tabs into five rooms"
```

---

### Task 3: Device header bar

**Files:**
- Modify: `internal/ui/view.go` (`View`, `layout`, new `headerBar`), `internal/ui/model_types.go` (no new state: derived each frame)
- Test: `internal/ui/layout_test.go` (new)

**Interfaces:**
- Consumes: `m.tgt()`, `m.stat()`, `m.scanned`.
- Produces: `func (m *Model) headerBar(w int) string`; `layout()` returns rects whose `y` starts at 1 and whose total height is `m.h-2`.

- [ ] **Step 1: Write the failing test** in `internal/ui/layout_test.go`:

```go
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
	if L["emu"].y != 1 || L["main"].y != 1 {
		t.Fatalf("panels must start below the header: %+v", L)
	}
	total := L["emu"].h + L["conn"].h + L["snap"].h + L["host"].h
	if total > m.h-2 {
		t.Fatalf("left column %d > %d", total, m.h-2)
	}
	m.sc = core.Scan{} // nothing selected: the header says so instead of rendering blanks
	if h := m.headerBar(140); !strings.Contains(h, "no device") {
		t.Fatalf("empty header: %q", h)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestHeaderBarAndLayout -count=1`
Expected: FAIL - `headerBar` undefined; `L["emu"].y` is 0.

- [ ] **Step 3: Implement the header**

Add `headerBar`: glyph + name + state (styled), serial, transport (emulator vs usb/wifi from `target`), then vitals from `m.stat()` (`CPU %`, `MEM %`, `BAT %` when present), right-aligned device count. In `layout()` use `bh := m.h - 2` and add `+1` to every rect's `y`; in `View()` render the header as line 0, the panels after it, pad to `m.h-1`, then the status bar.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/ui/ -count=1`
Expected: PASS (including `TestNarrowLayout`, adjusted to the new offsets).

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "feat(ui): device header bar with live vitals"
```

---

### Task 4: Activity rail

**Files:**
- Modify: `internal/ui/model_types.go` (`activity bool`, remove `logMode`), `internal/ui/model.go` (`New` default true), `internal/ui/keys.go` (`L` toggles it), `internal/ui/view.go` (`layout`, `panelActivity` replacing `panelLog`)
- Test: `internal/ui/layout_test.go`

**Interfaces:**
- Consumes: `core.CmdLog.Last(n)`.
- Produces: `Model.activity bool`; rect key `"activity"` present only when the rail is visible; `func (m *Model) panelActivity(r rect) []string`.

- [ ] **Step 1: Write the failing test** in `internal/ui/layout_test.go`:

```go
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
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestActivityRail -count=1`
Expected: FAIL - no `activity` rect; `L` currently cycles `logMode`.

- [ ] **Step 3: Implement the rail**

Replace `logMode` with `activity`: width 36 when `m.activity && m.w >= 120`, placed at the right edge (`main` shrinks by that width). Move the command-log rendering into `panelActivity` with the title "Activity" and newest entries at the bottom. Keep `L` as the toggle and update the footer hint to `L activity`. Delete the old bottom log panel and its rect.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/ui/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "feat(ui): activity rail replaces the command log panel"
```

---

### Task 5: Command bar

**Files:**
- Create: `internal/ui/command.go`
- Modify: `internal/ui/model_types.go` (`cmd *commandBar`), `internal/ui/keys.go` (`:` opens it; palette moves to Ctrl-P only), `internal/ui/view.go` (render above the status bar)
- Test: `internal/ui/command_test.go` (new)

**Interfaces:**
- Consumes: `m.actions()` (`action{group,title,key,req,run}`), `m.unmet(req)`, `fuzzy`.
- Produces: `type commandBar struct { ed *lineEdit; sel int; cands []action }`; `func newCommandBar() *commandBar`; `func (c *commandBar) match(m *Model) []action`; `func (c *commandBar) view(w int) []string`; `func (m *Model) commandKey(k tea.KeyMsg) tea.Cmd`.

- [ ] **Step 1: Write the failing test** in `internal/ui/command_test.go`:

```go
func TestCommandBarOpensCompletesRuns(t *testing.T) {
	m := New()
	m.focus, m.w, m.h = fMain, 120, 40
	m.handleKey(runeKey(":"))
	if m.cmd == nil {
		t.Fatal(": must open the command bar")
	}
	for _, r := range "debloat" {
		m.commandKey(runeKey(string(r)))
	}
	if len(m.cmd.cands) == 0 || !strings.Contains(strings.ToLower(m.cmd.cands[0].title), "debloat") {
		t.Fatalf("top completion: %+v", m.cmd.cands)
	}
	cmd := m.commandKey(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd == nil || m.cmd != nil {
		t.Fatalf("Enter must run the action and close: cmd=%v open=%v", cmd != nil, m.cmd != nil)
	}
	m.handleKey(runeKey(":"))
	m.commandKey(tea.KeyMsg{Type: tea.KeyEsc})
	if m.cmd != nil {
		t.Fatal("Esc must close without running")
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestCommandBarOpensCompletesRuns -count=1`
Expected: FAIL - `m.cmd`/`m.commandKey` undefined; `:` opens the palette today.

- [ ] **Step 3: Implement the command bar**

In `command.go`: `newCommandBar`, `match` (fuzzy over `group+" "+title`, skipping nothing - unavailable actions stay listed and are reported by `unmet` when chosen), `view` (up to 8 completion lines, selection highlighted, then the input line with a block cursor), and `commandKey` (`up`/`down`/`tab` move, `enter` runs, `esc`/`ctrl+c` closes, everything else edits). In `keys.go` route `:` to `m.cmd = newCommandBar()` (Ctrl-P keeps the palette) and, when `m.cmd != nil`, send KeyMsgs to `commandKey` before anything else. In `view.go` overwrite the last lines of the padded panel area with `m.cmd.view(m.w)`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/ui/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "feat(ui): : opens a command bar over the action registry"
```

---

### Task 6: Help generated from the registry

**Files:**
- Modify: `internal/ui/keys.go` (delete the `helpText` const; add `globalKeys []hint` and `func (m *Model) helpLines() []string`; `showHelp` uses it)
- Test: `internal/ui/ui_test.go`

**Interfaces:**
- Consumes: `m.rooms`, `m.order`, `m.tabs[id].Hints()`, `m.actions()`.
- Produces: `func (m *Model) helpLines() []string`.

- [ ] **Step 1: Write the failing test** in `internal/ui/ui_test.go`:

```go
func TestHelpCoversEveryHint(t *testing.T) {
	m := New()
	help := strings.Join(m.helpLines(), "\n")
	for _, room := range m.rooms {
		if !strings.Contains(help, room.name) {
			t.Fatalf("help misses room %q", room.name)
		}
	}
	for _, t := range m.tabs {
		for _, h := range t.Hints() {
			for _, k := range strings.Split(h.k, "/") {
				if k = strings.TrimSpace(k); k != "" && !strings.Contains(help, k) {
					t.Fatalf("%s: help misses key %q", t.id(), k)
				}
			}
		}
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/ui/ -run TestHelpCoversEveryHint -count=1`
Expected: FAIL - `helpLines` undefined.

- [ ] **Step 3: Implement generated help**

Move the always-true bindings from `helpText` into `globalKeys` (panes, mouse, palette, quit, undo, refresh, rooms). `helpLines` prints: global keys; then for each room, its name and each tab's name + `Hints()`; then the mouse paragraph. Keep the existing multi-line layout readable. Delete `helpText`.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/ui/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/ui
git commit -m "refactor(ui): generate help from rooms and tab hints"
```

---

### Task 7: Update the smoke test and docs

**Files:**
- Modify: `scripts/dev/smoke.sh`, `README.md`
- Test: `make smoke` (needs `pyte`)

**Interfaces:**
- Consumes: the room order and key bindings from Tasks 2-6.
- Produces: a green `make smoke` and a README whose key list matches the UI.

- [ ] **Step 1: Set up the smoke environment**

Run: `python3 -m venv /tmp/opencode/atui-venv && /tmp/opencode/atui-venv/bin/pip install pyte`
Expected: `pyte` installed.

- [ ] **Step 2: Run the current smoke test to see it fail**

Run: `make build && PATH=/tmp/opencode/atui-venv/bin:$PATH sh scripts/dev/smoke.sh`
Expected: FAIL - the script's `}`/`]` counts assume the old mode order.

- [ ] **Step 3: Fix the key sequence and the README**

Adjust the room/tab key counts in `smoke.sh` to the new order (Host is room 5, Optimize room 3, etc.) and replace the README "Keys" line with the new bindings (`: command`, Ctrl-P palette, `L activity`, rooms `{ }`, tabs `[ ]`). Keep every expected regex meaningful - do not weaken assertions to make it pass.

- [ ] **Step 4: Run it to verify it passes**

Run: `make build && PATH=/tmp/opencode/atui-venv/bin:$PATH sh scripts/dev/smoke.sh`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add scripts/dev/smoke.sh README.md
git commit -m "docs: document the cockpit keys and update the smoke test"
```

---

### Task 8: AVD directory containment

**Files:**
- Create: `internal/core/avd_path.go`, `internal/core/avd_path_test.go`
- Modify: `internal/core/avd_edit.go` (`DeleteAVD`, `RenameAVD`, `CloneAVD`, `WipeUserdataFiles`)

**Interfaces:**
- Consumes: `AVDHome`, `AVDDir`, `IniGet`, `ValidName`.
- Produces: `func SafeAVDDir(name string) (string, error)` - the AVD directory, or an error when it is outside `AVDHome` and not a real AVD directory (no `config.ini` with `AvdId=<name>`).

- [ ] **Step 1: Write the failing test** in `internal/core/avd_path_test.go`:

```go
func TestSafeAVDDirRefusesForeignPaths(t *testing.T) {
	oldHome := AVDHome
	AVDHome = t.TempDir()
	defer func() { AVDHome = oldHome }()

	victim := t.TempDir()
	_ = os.WriteFile(filepath.Join(victim, "precious.txt"), []byte("keep"), 0o644)
	_ = os.WriteFile(filepath.Join(AVDHome, "bad.ini"), []byte("path="+victim+"\n"), 0o644)
	if ok, _ := DeleteAVD("bad"); ok {
		t.Fatal("DeleteAVD must refuse an ini path outside the AVD home")
	}
	if _, err := os.Stat(filepath.Join(victim, "precious.txt")); err != nil {
		t.Fatal("victim directory was deleted")
	}

	good := filepath.Join(AVDHome, "good.avd")
	_ = os.MkdirAll(good, 0o755)
	_ = os.WriteFile(filepath.Join(good, "config.ini"), []byte("AvdId=good\n"), 0o644)
	_ = os.WriteFile(filepath.Join(AVDHome, "good.ini"), []byte("path="+good+"\n"), 0o644)
	if p, err := SafeAVDDir("good"); err != nil || p != good {
		t.Fatalf("good AVD: %q %v", p, err)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/core/ -run TestSafeAVDDirRefusesForeignPaths -count=1`
Expected: FAIL - `SafeAVDDir` undefined; `DeleteAVD` currently deletes the victim (it returns true).

- [ ] **Step 3: Implement containment**

`SafeAVDDir`: resolve `AVDDir(name)`; accept when it is inside `AVDHome` (via `filepath.Rel`) or when `<dir>/config.ini` contains `AvdId=<name>`; otherwise `error("refusing to touch %s: not an AVD directory")`. Use it at the start of `DeleteAVD`, `RenameAVD`, `CloneAVD` and `WipeUserdataFiles`, returning the error message through the existing `(bool, string)` signatures; keep the `p != "" && p != "/"` guard as a second line of defence.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/core/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/core
git commit -m "fix(core): never delete or move outside the AVD directory"
```

---

### Task 9: Timeline with revert-to-point

**Files:**
- Modify: `internal/core/journal.go` (`RevertToPoint`), `internal/ui/tab_journal.go` (grouped timeline, `U` revert-to-here)
- Test: `internal/core/engine_test.go`, `internal/ui/shortcuts_test.go`

**Interfaces:**
- Consumes: `LoadJournal`, `RevertEntry`, `RevertEntries`.
- Produces: `func RevertToPoint(serial string, id int64) (done, failed int, msgs []string)` - reverts every live entry of the device that comes after `id` in the journal, newest first.

- [ ] **Step 1: Write the failing core test** in `internal/core/engine_test.go`:

```go
func TestRevertToPoint(t *testing.T) {
	f, p := setup(t)
	f.kv["settings/global/window_animation_scale"] = "1.0"
	_ = ApplyOp(p, "g1", "one", Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "0.5", false)
	mid := LoadJournal()[0].ID
	_ = ApplyOp(p, "g2", "two", Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "0.1", false)
	done, failed, _ := RevertToPoint(p.Serial, mid)
	if done != 1 || failed != 0 {
		t.Fatalf("revert-to-point: %d/%d", done, failed)
	}
	if f.kv["settings/global/window_animation_scale"] != "0.5" {
		t.Fatalf("value: %q", f.kv["settings/global/window_animation_scale"])
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/core/ -run TestRevertToPoint -count=1`
Expected: FAIL - `RevertToPoint` undefined.

- [ ] **Step 3: Implement it**

`RevertToPoint` finds the index of `id` in `LoadJournal()`, then walks from the end down to `idx+1`, reverting entries whose `Serial` matches and that are not reverted/irreversible, collecting the results like `RevertAll`. In `tab_journal.go`, group rows by `Group` (newest first), show before → after per entry, keep `Enter` (revert one) and add `U` on a row to call `RevertToPoint(serial, entry.ID)` behind the existing typed confirmation. Add a UI test that writes two grouped entries to a temporary `core.DataDir`, renders the Journal tab, and asserts both groups appear newest first.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./internal/core/ ./internal/ui/ -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/core internal/ui
git commit -m "feat: revert the device to any point in the journal timeline"
```

---

### Task 10: Plan preview before mutating

**Files:**
- Create: `internal/core/plan.go`, `internal/core/plan_test.go`, `internal/ui/plan.go`
- Modify: `internal/ui/tab_tweaks.go` (`confirmThen` shows a plan), `internal/ui/tab_debloat.go` (`batch` shows a plan)
- Test: `internal/core/plan_test.go`, `internal/ui/ui_test.go`

**Interfaces:**
- Consumes: `Op.resolved`, `Op.Read`, `Op.writeScript`, `Op.unsetScript`, `Profile`.
- Produces: `type PlanLine struct { Op Op; Command, Current, Next string; Exists, Reversible bool }`; `func PlanOp(serial string, o Op, val string, unset bool) PlanLine`; `func (m *Model) plan(title string, lines []core.PlanLine, run cont)`.

- [ ] **Step 1: Write the failing core test** in `internal/core/plan_test.go`:

```go
func TestPlanOpDescribesTheChange(t *testing.T) {
	f, p := setup(t)
	f.kv["settings/global/window_animation_scale"] = "1.0"
	pl := PlanOp(p.Serial, Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "0.5", false)
	if pl.Current != "1.0" || !pl.Exists || pl.Next != "0.5" || !pl.Reversible {
		t.Fatalf("plan: %+v", pl)
	}
	if !strings.Contains(pl.Command, "settings put global window_animation_scale 0.5") {
		t.Fatalf("command: %q", pl.Command)
	}
	if u := PlanOp(p.Serial, Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "", true); u.Next != "" || !strings.Contains(u.Command, "settings delete") {
		t.Fatalf("unset plan: %+v", u)
	}
}
```

- [ ] **Step 2: Run it to verify it fails**

Run: `go test ./internal/core/ -run TestPlanOpDescribesTheChange -count=1`
Expected: FAIL - `PlanOp` undefined.

- [ ] **Step 3: Implement**

`PlanOp` resolves the op, reads the current value (`Current`, `Exists`), builds `Command` from `writeScript`/`unsetScript`, sets `Next` (`"(delete)"` when unset) and `Reversible` (true unless `Kind == "cleanup"` or `Kind == "shell"` with no `Undo`). Add `planModal` in `internal/ui/plan.go` (`update` handles Enter/Esc, `view` lists command, current → next and a one-shot marker, footer "Enter applies · Esc cancels"), and `m.plan` pushing it. In `tab_tweaks.activate` replace `m.confirm(msg, …)` with `m.plan(it.Title, lines, run)` (safe tweaks still apply immediately), and in `tab_debloat.batch` build one line per package (`pkg: installed → disabled`) before the existing `run`. Add a UI test: Enter runs the continuation, Esc does not.

- [ ] **Step 4: Run the tests to verify they pass**

Run: `go test -race ./... -count=1`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/core internal/ui
git commit -m "feat: preview every mutation as a plan before applying it"
```

---

## Roadmap (not in this plan)

- **Streams and performance:** bottom drawer for stream tabs; one persistent `adb shell` per device; `adb track-devices` instead of polling. Needs its own plan - the shell session protocol is an engineering spike.
- **Power:** multi-device compare, session export (`internal/app` command layer), playbooks, ASCII glyph fallback, `internal/app` extraction of the CLI verbs.
- **Cleanups found during review:** `newTask` data race (`modal_task.go`), `httpGet` nil request, `Download` without a timeout, `extractAPKs` slice panic - each is a small standalone fix and should be committed before the cockpit work if they are not fixed separately first.
