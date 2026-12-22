package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/madushas/android-tui/internal/core"
)

// narrow terminals (<90 cols) show one column at a time: the lists, or the main panel once it has focus.
func (m *Model) narrow() bool { return m.w < 90 }

// mainOnly: the main panel owns the whole screen (zoom, or narrow terminal with focus in the main panel).
func (m *Model) mainOnly() bool { return m.zoom || (m.narrow() && m.focus == fMain) }

func (m *Model) layout() map[string]rect {
	bh := m.h - 2 // header + status bar
	if m.mainOnly() {
		return map[string]rect{"main": {0, 1, m.w, bh}}
	}
	lw := max(30, min(42, m.w*3/10))
	if m.w < 100 {
		lw = max(26, m.w/3)
	}
	listsOnly := m.narrow() // focus is in a list pane here (mainOnly handled above)
	if listsOnly {
		lw = m.w
	}
	hostH := 0
	if bh >= 30 {
		hostH = 7
	}
	snapH := 6
	if bh >= 34 {
		snapH = 8
	}
	rest := bh - hostH - snapH
	if rest < 10 {
		hostH, rest = 0, bh-snapH
	}
	actW := 0
	if m.activity && m.w >= 120 {
		actW = 36
	}
	L := map[string]rect{
		"dev":  {0, 1, lw, rest},
		"snap": {0, 1 + rest, lw, snapH},
	}
	if hostH > 0 {
		L["host"] = rect{0, 1 + rest + snapH, lw, hostH}
	}
	if !listsOnly {
		L["main"] = rect{lw, 1, m.w - lw - actW, bh}
		if actW > 0 {
			L["activity"] = rect{m.w - actW, 1, actW, bh}
		}
	}
	return L
}

func (m *Model) View() string {
	if m.w < 60 || m.h < 14 {
		return sErr.Render(fmt.Sprintf("terminal too small (%dx%d) — need 60x14", m.w, m.h))
	}
	L := m.layout()
	m.rects = L
	var lines []string
	if m.mainOnly() {
		lines = m.panelMain(L["main"])
	} else {
		left := m.panelDevices(L["dev"])
		left = append(left, m.panelSnaps(L["snap"])...)
		if r, ok := L["host"]; ok {
			left = append(left, m.panelHost(r)...)
		}
		if mr, ok := L["main"]; ok {
			lines = hjoin(left, m.panelMain(mr))
			if ar, ok := L["activity"]; ok {
				lines = hjoin(lines, m.panelActivity(ar))
			}
		} else {
			lines = left
		}
	}
	lines = append([]string{m.headerBar(m.w)}, lines...)
	for len(lines) < m.h-1 {
		lines = append(lines, "")
	}
	if m.cmd != nil { // the command bar and its completions sit just above the status bar
		cl := m.cmd.view(m.w)
		for i := range cl {
			lines[len(lines)-len(cl)+i] = cl[i]
		}
	}
	lines = append(lines[:m.h-1], m.bar())
	m.topBox = rect{}
	for i, md := range m.modals {
		b := md.view(m.w, m.h)
		x, y := centerXY(b, m.w, m.h)
		if p, ok := md.(placedModal); ok {
			x, y = p.place(b, m.w, m.h)
		}
		if i == len(m.modals)-1 && len(b) > 0 {
			m.topBox = rect{x, y, sw(b[0]), len(b)}
		}
		lines = overlay(lines, b, x, y)
	}
	return strings.Join(lines, "\n")
}

// ─────────────── list panels ───────────────

type lrow struct{ plain, styled, right string }

// headerBar is the one-line device context: state, name, serial, kind and live vitals from the last poll.
func (m *Model) headerBar(w int) string {
	t := m.tgt()
	left := " " + sDim.Render("no device")
	if t.valid() {
		g, gs := m.glyph(t.state(), t.isEmu())
		left = " " + sty(gs).Render(g) + " " + sBold.Render(t.name())
		if st := t.state(); st != "" {
			left += sty(gs).Render("  " + st)
		}
		if s := t.serial(); s != "" {
			left += sDim.Render("  " + s)
		}
		kind := "adb"
		if t.isEmu() {
			kind = "emulator"
		}
		left += sDim.Render("  · " + kind)
	}
	right := ""
	if st := m.stat(); st != nil {
		if n := len(st.CPU); n > 0 {
			right += fmt.Sprintf("  CPU %3.0f%%", st.CPU[n-1])
		}
		if st.MemTotal > 0 {
			right += fmt.Sprintf("  MEM %3.0f%%", 100*float64(st.MemUsed)/float64(st.MemTotal))
		}
		if st.Bat != nil {
			right += fmt.Sprintf("  BAT %d%%", st.Bat.Level)
		}
		if right != "" {
			right += " "
		}
	}
	return fit(left, w-sw(right)) + sDim.Render(right)
}

func listBody(rows []lrow, sel int, top *int, w, h int, focused bool) []string {
	if sel >= *top+h {
		*top = sel - h + 1
	}
	if sel < *top {
		*top = sel
	}
	*top = max(0, min(*top, max(0, len(rows)-h)))
	var out []string
	for i := 0; i < h; i++ {
		k := *top + i
		if k >= len(rows) {
			break
		}
		r := rows[k]
		gap := w - sw(r.plain) - sw(r.right) - 1
		if k == sel {
			l := r.plain + strings.Repeat(" ", max(1, gap)) + r.right
			if focused {
				out = append(out, sSel.Render(fit(l, w)))
			} else {
				out = append(out, sBold.Render(fit("▸"+strings.TrimPrefix(l, " "), w)))
			}
			continue
		}
		out = append(out, r.styled+strings.Repeat(" ", max(1, gap))+sDim.Render(r.right))
	}
	return out
}

func (m *Model) glyph(state string, emu bool) (string, string) {
	switch state {
	case "running":
		if emu {
			return "●", "ok"
		}
		return "◆", "ok"
	case "device":
		return "◆", "ok"
	case "booting":
		return string([]rune("◐◓◑◒")[(m.frame/4)%4]), "warn"
	case "stopped":
		return "○", "dim"
	case "saved":
		return "○", "dim"
	}
	return "◇", "err"
}

func (m *Model) panelDevices(r rect) []string {
	var rows []lrow
	for _, d := range m.devices() {
		g, st := m.glyph(d.state(), d.isEmu())
		name := d.name()
		nm := sty("")
		if d.state() == "stopped" || d.state() == "saved" {
			nm = sDim
		}
		right := ""
		if d.isEmu() {
			if d.emu.Custom {
				name += " ★"
			}
			right = d.emu.Info.Short()
		} else {
			right = d.conn.Transport
			if d.conn.State != "device" && d.conn.State != "saved" {
				right = d.conn.State
			}
		}
		if sw(name)+sw(right)+5 > r.w-2 {
			right = ""
		}
		rows = append(rows, lrow{" " + g + " " + name, " " + sty(st).Render(g) + " " + nm.Render(name), right})
	}
	foot := ""
	if len(rows) > 0 {
		foot = fmt.Sprintf("%d of %d", min(m.devSel+1, len(rows)), len(rows))
	} else if m.scanned {
		rows = append(rows, lrow{" no devices — p pair · n new AVD", sDim.Render(" no devices — p pair · n new AVD"), ""})
	} else {
		rows = append(rows, lrow{" scanning…", sDim.Render(" scanning…"), ""})
	}
	sel := m.devSel
	if len(m.devices()) == 0 {
		sel = -1
	}
	title := sBold.Render("[1] Devices")
	if m.focus == fDev {
		title = sAccB.Render("[1] Devices")
	}
	return box(title, listBody(rows, sel, &m.devTop, r.w-2, r.h-2, m.focus == fDev), r.w, r.h, m.focus == fDev, foot)
}

func (m *Model) panelSnaps(r rect) []string {
	t := m.tgt()
	title := "[3] AVD snapshots"
	var rows []lrow
	if t.isEmu() {
		title += " · " + t.emu.Name
		for _, s := range m.snaps {
			n := s.name
			if n == "default_boot" {
				n += " ⚡"
			}
			rows = append(rows, lrow{" " + n, " " + n, s.size})
		}
		if len(rows) == 0 {
			h := " no snapshots"
			if t.online() {
				h += " — n to save"
			}
			rows = append(rows, lrow{h, sDim.Render(h), ""})
		}
	} else {
		rows = append(rows, lrow{" (emulators only)", sDim.Render(" (emulators only)"), ""})
	}
	f := m.focus == fSnap
	if f {
		title = sAccB.Render(title)
	} else {
		title = sBold.Render(title)
	}
	sel := m.snapSel
	if len(m.snaps) == 0 {
		sel = -1
	}
	foot := ""
	if len(m.snaps) > 0 {
		foot = fmt.Sprintf("%d of %d", m.snapSel+1, len(m.snaps))
	}
	return box(title, listBody(rows, sel, &m.snapTop, r.w-2, r.h-2, f), r.w, r.h, f, foot)
}

func (m *Model) panelHost(r rect) []string {
	h := m.host
	bw := max(6, r.w-2-17)
	memP := 0.0
	if h.MemTotal > 0 {
		memP = 100 * float64(h.MemUsed) / float64(h.MemTotal)
	}
	active, rss := 0, int64(0)
	for _, e := range m.sc.Emus {
		if e.Active() {
			active++
			rss += e.RSS
		}
	}
	kvm := sOK.Render("✓ ok")
	if h.KVM != "ok" && h.KVM != "" {
		kvm = sErr.Render("✗ " + h.KVM)
	}
	upd := ""
	if m.upd > 0 {
		upd = sWarn.Render(fmt.Sprintf("   ⬆ %d SDK update(s): u", m.upd))
	}
	body := []string{
		" " + sBold.Render("CPU ") + loadStyle(h.CPU).Render(bar(h.CPU/100, bw)) + fmt.Sprintf(" %3.0f%%", h.CPU),
		" " + sBold.Render("MEM ") + loadStyle(memP).Render(bar(memP/100, bw)) + fmt.Sprintf(" %3.0f%%", memP),
		fmt.Sprintf(" EMU %d active · %s RSS", active, human(float64(rss)*1024)),
		fmt.Sprintf(" DSK %s free (AVD volume)", human(float64(h.DiskFree))),
		" KVM " + kvm + upd,
	}
	return box(sBold.Render("Host"), body, r.w, r.h, false, "")
}

// panelActivity is the right rail: the newest command-log entries plus what is running now.
func (m *Model) panelActivity(r rect) []string {
	ents := core.CmdLog.Last(r.h - 2)
	var body []string
	for _, e := range ents {
		st := map[string]string{"cmd": "bold", "ok": "ok", "err": "err", "info": "blue"}[e.Kind]
		body = append(body, " "+sDim.Render(e.T.Format("15:04:05"))+" "+sty(st).Render(strings.ReplaceAll(e.Text, "\n", " ")))
	}
	foot := fmt.Sprintf("%d entries", len(ents))
	if m.busy > 0 {
		foot = fmt.Sprintf("%s %d working · %s", spinner(m.frame), m.busy, foot)
	}
	return box(sBold.Render("Activity"), body, r.w, r.h, false, foot)
}

func (m *Model) panelMain(r rect) []string {
	tabs := m.curTabs()
	cur := m.curIdx()
	mi, lo, hi := m.roomRange()
	f := m.focus == fMain
	// title row: modes
	var sb strings.Builder
	m.roomHits = nil
	x := r.x + 3
	for i, md := range m.rooms {
		lbl := " " + md.name + " "
		st := sDim
		if i == mi {
			st = sRev
			if f {
				st = sSel
			}
		}
		sb.WriteString(st.Render(lbl))
		m.roomHits = append(m.roomHits, [3]int{x, x + sw(lbl), i})
		x += sw(lbl)
		if i < len(m.rooms)-1 {
			sb.WriteString(sDim.Render("│"))
			x++
		}
	}
	if m.zoom {
		sb.WriteString(sWarn.Render("   ZOOM · Z or Esc to exit"))
	} else if m.narrow() {
		sb.WriteString(sDim.Render("  Esc: lists"))
	} else if r.w > 90 {
		sb.WriteString(sDim.Render("   { } mode · [ ] tab · . menu"))
	}
	// first body row: tabs of the current mode
	var tb strings.Builder
	m.tabHits = nil
	x = r.x + 1
	for i := lo; i < hi; i++ {
		lbl := " " + tabs[i].Name() + " "
		st := sDim
		if i == cur {
			st = sAccB.Underline(true)
		}
		tb.WriteString(st.Render(lbl))
		m.tabHits = append(m.tabHits, [3]int{x, x + sw(lbl), i})
		x += sw(lbl)
		if i < hi-1 {
			tb.WriteString(sDim.Render("│"))
			x++
		}
	}
	t := m.tgt()
	foot := m.rooms[mi].name + " › " + tabs[cur].Name() // breadcrumb
	if t.valid() {
		kind := "adb"
		if t.isEmu() {
			kind = "emulator"
		}
		foot += " · " + kind + " · " + t.name()
	}
	if tf := tabs[cur].Footer(); tf != "" {
		foot += " · " + tf
	}
	body := append([]string{fit(tb.String(), r.w-2)}, tabs[cur].View(m, r.w-2, r.h-3, f)...)
	return box(sb.String(), body, r.w, r.h, f, foot)
}

func (m *Model) bar() string {
	var hs []hint
	switch m.focus {
	case fDev:
		if m.tgt().isEmu() {
			hs = []hint{{"s", "start"}, {"x", "stop"}, {"r", "restart"}, {"c", "cold"}, {"S", "shot"}, {"I", "install"}, {"t", "shell"}, {"n", "new"}, {"d", "del"}, {"e", "edit"}, {":", "command"}, {"?", "help"}}
		} else {
			hs = []hint{{"⏎", "open/connect"}, {"p", "QR pair"}, {"c", "connect"}, {"d", "disconnect"}, {"s", "save"}, {"S", "shot"}, {"I", "install"}, {"t", "shell"}, {":", "command"}, {"?", "help"}}
		}
	case fSnap:
		hs = []hint{{"⏎", "boot"}, {"l", "load live"}, {"n", "save new"}, {"d", "delete"}, {"Tab", "next"}, {"?", "help"}}
	default:
		hs = append(m.tab().Hints(), hint{"Esc", "back"}, hint{"?", "help"})
	}
	var left strings.Builder
	for _, h := range hs {
		left.WriteString(sAccB.Render(" "+h.k) + sDim.Render(" "+h.l+" "))
	}
	right := ""
	switch {
	case m.toast != "":
		st := toastStyle(m.toastK)
		right = st.Render(" " + clipS(m.toast, m.w/2+10) + " ")
	case m.busy > 0:
		right = sAcc.Render(fmt.Sprintf(" %s %d working ", spinner(m.frame), m.busy))
	}
	if m.rec != nil {
		el := int(time.Since(m.rec.t0).Seconds())
		right = sErrB.Render(fmt.Sprintf(" ● REC %d:%02d ", el/60, el%60)) + right
	}
	return fit(fit(left.String(), m.w-sw(right))+right, m.w)
}

func toastStyle(k string) lipglossStyle {
	switch k {
	case "ok":
		return sOKB
	case "err":
		return sErrB
	}
	return sWarnB
}
