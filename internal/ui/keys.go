package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// globalKeys are the bindings that work everywhere, whatever has focus.
var globalKeys = []hint{
	{"Tab", "cycle panes"},
	{"1/2/3", "devices · AVD snapshots · main panel"},
	{"{ }", "switch room"},
	{"[ ]", "switch tab"},
	{"→/l", "enter the main panel"},
	{"Z", "zoom the main panel"},
	{"Esc", "back"},
	{"j/k", "move"},
	{"g/G", "top / bottom"},
	{"/", "filter"},
	{"r", "reload"},
	{"Enter", "activate"},
	{":", "command bar"},
	{"Ctrl-P", "action palette"},
	{"Ctrl-Z", "undo the last change"},
	{"F5/Ctrl-R", "refresh"},
	{"L", "activity rail on/off"},
	{"q", "quit"},
}

// helpLines is the keyboard reference, generated from the rooms and each tab's own hints so it cannot drift.
func (m *Model) helpLines() []string {
	out := []string{fmt.Sprintf("android-tui %s — Android device & emulator suite", core.Version), "", "Global"}
	for _, h := range globalKeys {
		out = append(out, fmt.Sprintf("  %-12s %s", h.k, h.l))
	}
	out = append(out, "", "Mouse", "  click selects · double-click = Enter · right-click / . / Ctrl-O = context menu · wheel scrolls")
	for _, rd := range m.rooms {
		out = append(out, "", rd.name)
		for _, id := range rd.ids {
			tb := m.tabs[id]
			out = append(out, "  "+tb.Name())
			for _, h := range tb.Hints() {
				out = append(out, fmt.Sprintf("    %-12s %s", h.k, h.l))
			}
		}
	}
	out = append(out, "", "Every adb command android-tui runs appears in the Activity rail. Config: android-tui config")
	return out
}

func (m *Model) showHelp() {
	m.push(newViewer("Help", m.helpLines()))
}

func (m *Model) setFocus(f focusT) {
	m.focus = f
	if f != fMain {
		m.zoom = false
	}
	m.checkSelect()
}

func (m *Model) cycle(d int) {
	order := []focusT{fDev, fSnap, fMain}
	for i, f := range order {
		if f == m.focus {
			m.setFocus(order[(i+d+len(order))%len(order)])
			return
		}
	}
}

// switchTab cycles through the tabs of the current mode only (≤5); { } change mode.
func (m *Model) switchTab(d int) {
	_, lo, hi := m.roomRange()
	n := hi - lo
	m.tabIdx = lo + (m.curIdx()-lo+d+n)%n
}

func move(s string, sel *int, n, page int) bool {
	switch s {
	case "up", "k":
		*sel--
	case "down", "j":
		*sel++
	case "pgup":
		*sel -= page
	case "pgdown":
		*sel += page
	case "home", "g":
		*sel = 0
	case "end", "G":
		*sel = n - 1
	default:
		return false
	}
	*sel = max(0, min(*sel, n-1))
	return true
}

func (m *Model) handleKey(k tea.KeyMsg) tea.Cmd {
	if m.cmd != nil {
		return m.commandKey(k)
	}
	s := k.String()
	if s == "ctrl+o" { // context menu that also works inside text-input tabs, where "." is just a character
		return m.openContextAtSelection()
	}
	typing := m.focus == fMain && m.tab().Typing()
	switch {
	case s == "ctrl+c":
		m.quitting = true
		return nil
	case typing && (s == "ctrl+n" || s == "ctrl+b"):
		m.switchTab(map[bool]int{true: 1, false: -1}[s == "ctrl+n"])
		return nil
	case s == "ctrl+z":
		return m.undoLast()
	case s == "ctrl+p":
		return m.palette()
	case !typing && s == ":":
		m.cmd = newCommandBar()
		m.cmd.cands = m.cmd.match(m)
		return nil
	case s == "tab":
		m.cycle(1)
		return nil
	case s == "shift+tab":
		m.cycle(-1)
		return nil
	}
	if !typing {
		switch s {
		case "q":
			m.quitting = true
			return nil
		case "?":
			m.showHelp()
			return nil
		case ".", "shift+f10":
			return m.openContextAtSelection()
		case "Z":
			m.zoom = !m.zoom
			if m.zoom {
				m.focus = fMain
			}
			return nil
		case "1":
			m.setFocus(fDev)
			return nil
		case "2":
			m.setFocus(fSnap)
			return nil
		case "3":
			m.setFocus(fMain)
			return nil
		case "[":
			m.switchTab(-1)
			return nil
		case "]":
			m.switchTab(1)
			return nil
		case "{":
			m.switchRoom(-1)
			return nil
		case "}":
			m.switchRoom(1)
			return nil
		case "L":
			m.activity = !m.activity
			return nil
		case "f5", "ctrl+r":
			m.tab().Reload()
			m.say("refreshing…")
			return m.refreshNow()
		}
	}
	switch m.focus {
	case fDev:
		return m.keyDev(s)
	case fSnap:
		return m.keySnap(s)
	}
	handled, cmd := m.tab().Key(m, k)
	if !handled && (s == "esc" || (s == "h" && m.tab().id() != "files") || (s == "left" && m.tab().id() != "files")) {
		m.setFocus(fDev)
	}
	return cmd
}

// keyDev drives the device list: movement, then the keys of the selected target's kind (emulator or connection).
func (m *Model) keyDev(s string) tea.Cmd {
	page := max(1, m.rects["dev"].h-2)
	if move(s, &m.devSel, len(m.devices()), page) {
		m.checkSelect()
		return nil
	}
	if m.tgt().isEmu() {
		return m.keyEmu(s)
	}
	return m.keyConn(s)
}

func (m *Model) keyEmu(s string) tea.Cmd {
	e := m.emuTarget()
	switch s {
	case "right", "l":
		m.setFocus(fMain)
		return nil
	case "n":
		return m.newAVD()
	case "u":
		return m.maintenance()
	case "D":
		return m.doctor()
	}
	if e == nil {
		return nil
	}
	switch s {
	case "s", "enter":
		if e.State == "stopped" {
			return m.startEmu(e.Name, "warm")
		} else if s == "enter" {
			m.setFocus(fMain)
		} else {
			m.say(e.Name + " is already " + e.State)
		}
	case "H":
		if !e.Active() {
			return m.startEmu(e.Name, "headless")
		}
		m.say(e.Name + " is already " + e.State)
	case "x":
		return m.stopEmu()
	case "r":
		return m.startEmu(e.Name, "warm")
	case "c":
		return m.startEmu(e.Name, "cold")
	case "W":
		return m.wipeEmu()
	case "d":
		return m.deleteEmu()
	case "e":
		m.gotoTab("avd")
	case "E":
		return m.rawEdit()
	case "i":
		return m.changeImage(e.Name)
	case "F":
		return m.editFlags(e.Name)
	case "R":
		return m.renameEmu()
	case "C":
		return m.cloneEmu()
	case "o":
		return m.emuLog()
	case "S":
		return m.screenshot("save")
	case "I":
		return m.installAPK("")
	case "t":
		if m.tgt().online() {
			return m.ext(false, "adb", "-s", e.Serial, "shell")
		}
	case "M":
		return m.scrcpy()
	}
	return nil
}

func (m *Model) keyConn(s string) tea.Cmd {
	conn := m.tabs["connect"].(*connectTab)
	switch s {
	case "p":
		return conn.qrPair(m)
	case "c":
		return conn.connectPrompt(m)
	case "a":
		m.ask("Name", "My phone", func(m *Model, n string) tea.Cmd {
			m.ask("host:port", "192.0.2.", func(m *Model, a string) tea.Cmd {
				if n != "" && a != "" {
					core.AddSaved(n, a)
				}
				return m.refreshNow()
			})
			return nil
		})
	case "right", "l":
		m.setFocus(fMain)
		return nil
	}
	c := m.tgt().conn
	if c == nil {
		return nil
	}
	cc := *c
	switch s {
	case "enter":
		if cc.State == "saved" {
			return conn.msgJob(m, "connect", func() (bool, string) { return core.AdbConnect(cc.Addr) })
		}
		m.setFocus(fMain)
	case "d":
		if cc.State == "saved" {
			core.RemoveSaved(cc.Addr)
			return m.refreshNow()
		}
		if strings.HasPrefix(cc.Transport, "wifi") {
			return conn.msgJob(m, "disconnect", func() (bool, string) {
				r := core.Run([]string{"adb", "disconnect", cc.Serial}, core.Opt{})
				return r.OK(), core.AdbMsg(r)
			})
		}
		m.say("USB devices can't be disconnected — unplug the cable")
	case "s":
		conn.saveDev(m, core.Device{Serial: cc.Serial, Model: cc.Model, Transport: cc.Transport})
		return m.refreshNow()
	case "S":
		return m.screenshot("save")
	case "I":
		return m.installAPK("")
	case "t":
		if cc.Online() {
			return m.ext(false, "adb", "-s", cc.Serial, "shell")
		}
	case "M":
		return m.scrcpy()
	}
	return nil
}

func (m *Model) keySnap(s string) tea.Cmd {
	if move(s, &m.snapSel, len(m.snaps), max(1, m.rects["snap"].h-2)) {
		return nil
	}
	e := m.emuTarget()
	if s == "esc" || s == "h" || s == "left" {
		m.setFocus(fDev)
		return nil
	}
	if e == nil {
		return nil
	}
	sel := ""
	if m.snapSel >= 0 && m.snapSel < len(m.snaps) {
		sel = m.snaps[m.snapSel].name
	}
	switch {
	case s == "n":
		if !e.Online() {
			m.say(e.Name + " must be running to save a snapshot")
			return nil
		}
		m.ask("Snapshot name", "snap-"+time.Now().Format("20060102-1504"), func(m *Model, v string) tea.Cmd {
			if v == "" {
				return nil
			}
			m.snapsFor = ""
			return m.act("snapshot "+v, func() (bool, string) { return core.SaveSnapshot(*e, v) })
		})
	case s == "enter" && sel != "":
		return m.act("boot from "+sel, func() (bool, string) { return core.StartMode(e.Name, "snap", sel) })
	case s == "l" && sel != "":
		if e.Online() {
			return m.act("load "+sel, func() (bool, string) { return core.LoadSnapshotLive(*e, sel) })
		}
		m.say("needs a running emulator — Enter boots from it instead")
	case s == "d" && sel != "":
		m.confirm("Delete snapshot '"+sel+"'?", true, func(m *Model) tea.Cmd {
			m.snapsFor = ""
			var cur *core.Emu
			if e.Online() {
				cur = e
			}
			return m.act("delete "+sel, func() (bool, string) {
				if cur != nil {
					return core.DeleteSnapshot(*cur, sel)
				}
				return core.DeleteSnapshot(core.Emu{Name: e.Name}, sel)
			})
		})
	}
	return nil
}

func (m *Model) handleMouse(msg tea.MouseMsg) tea.Cmd {
	ev, ok := m.normMouse(msg)
	if !ok {
		return nil
	}
	R := m.rects
	var cmd tea.Cmd
	switch {
	case R["dev"].in(ev.x, ev.y):
		cmd = m.mouseList(ev, fDev, R["dev"], &m.devSel, m.devTop, len(m.devices()))
	case R["snap"].in(ev.x, ev.y):
		cmd = m.mouseList(ev, fSnap, R["snap"], &m.snapSel, m.snapTop, len(m.snaps))
	case R["main"].in(ev.x, ev.y):
		cmd = m.mouseMain(ev, R["main"])
	}
	m.checkSelect()
	return cmd
}

// mouseList handles a gesture on one of the left-hand lists: wheel scrolls, click selects, double-click activates
// (same as Enter), right-click selects and opens the context menu.
func (m *Model) mouseList(ev mouseEv, f focusT, r rect, sel *int, top, n int) tea.Cmd {
	m.setFocus(f)
	if ev.kind == mWheel {
		*sel = max(0, min(n-1, *sel+ev.dy*wheelStep))
		return nil
	}
	onRow := false
	if i := top + ev.y - r.y - 1; i >= 0 && i < n {
		*sel, onRow = i, true
	}
	m.checkSelect()
	switch ev.kind {
	case mDouble:
		if onRow {
			return m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
	case mRight:
		return m.openContext(ev.x, ev.y, onRow)
	}
	return nil
}

// mouseMain handles a gesture in the main panel: the title row switches mode, the first body row switches tab,
// everything below belongs to the current tab.
func (m *Model) mouseMain(ev mouseEv, r rect) tea.Cmd {
	if ev.kind == mWheel {
		m.tab().Scroll(ev.dy * wheelStep)
		return nil
	}
	m.focus = fMain
	row := ev.y - r.y
	if row <= 1 {
		if ev.kind == mRight {
			return m.openContext(ev.x, ev.y, false)
		}
		if row == 0 {
			m.clickRoom(ev.x)
		} else {
			m.clickTab(ev.x)
		}
		return nil
	}
	tab, y := m.tab(), row-2
	tab.Click(m, y)
	onRow := true
	if h, ok := tab.(rowHitter); ok {
		onRow = h.hitRow(y)
	}
	switch ev.kind {
	case mDouble:
		if onRow && !tab.Typing() {
			return m.handleKey(tea.KeyMsg{Type: tea.KeyEnter})
		}
	case mRight:
		return m.openContext(ev.x, ev.y, onRow)
	}
	return nil
}
