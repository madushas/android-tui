package ui

// devices returns the selectable targets in display order: emulators, then adb connections.
func (m *Model) devices() []target {
	var out []target
	for i := range m.sc.Emus {
		out = append(out, target{emu: &m.sc.Emus[i]})
	}
	for i := range m.sc.Conns {
		out = append(out, target{conn: &m.sc.Conns[i]})
	}
	return out
}

// tgt returns the selected target, or the zero target when nothing is selected. The selection is clamped, so a
// stale index (a device disappeared between two scans) can never index past the end.
func (m *Model) tgt() target {
	if n := len(m.sc.Emus) + len(m.sc.Conns); n > 0 {
		if i := max(0, min(m.devSel, n-1)); i < len(m.sc.Emus) {
			return target{emu: &m.sc.Emus[i]}
		} else if j := i - len(m.sc.Emus); j < len(m.sc.Conns) {
			return target{conn: &m.sc.Conns[j]}
		}
	}
	return target{}
}

// selectDevice moves the selection to the device with this serial (or AVD name); false if absent.
func (m *Model) selectDevice(serial string) bool {
	for i, d := range m.devices() {
		if d.serial() == serial || d.name() == serial {
			m.devSel = i
			m.checkSelect()
			return true
		}
	}
	return false
}

func (m *Model) curTabs() []Tab {
	var ts []Tab
	for _, id := range m.order {
		ts = append(ts, m.tabs[id])
	}
	return ts
}

// curIdx is the current flat tab index (clamped).
func (m *Model) curIdx() int { return min(m.tabIdx, len(m.order)-1) }

// roomRange returns the current mode's index and the [lo,hi) range of its tabs in m.order.
func (m *Model) roomRange() (mi, lo, hi int) {
	idx, off := m.curIdx(), 0
	for i, md := range m.rooms {
		if idx < off+len(md.ids) {
			return i, off, off + len(md.ids)
		}
		off += len(md.ids)
	}
	return 0, 0, len(m.order)
}

// selectRoom jumps to mode ni, resuming the tab last used there.
func (m *Model) selectRoom(ni int) {
	ms := m.rooms
	if ni < 0 || ni >= len(ms) {
		return
	}
	mi, _, _ := m.roomRange()
	m.lastTab[mi] = m.curIdx()
	start := 0
	for i := 0; i < ni; i++ {
		start += len(ms[i].ids)
	}
	to := start
	if l := m.lastTab[ni]; l >= start && l < start+len(ms[ni].ids) {
		to = l
	}
	m.tabIdx = to
	m.checkSelect()
}

func (m *Model) switchRoom(d int) {
	mi, _, _ := m.roomRange()
	n := len(m.rooms)
	m.selectRoom((mi + d + n) % n)
}

func (m *Model) clickRoom(x int) {
	for _, h := range m.roomHits {
		if x >= h[0] && x < h[1] {
			m.selectRoom(h[2])
		}
	}
}

func (m *Model) tab() Tab {
	return m.tabs[m.order[m.curIdx()]]
}

func (m *Model) gotoTab(id string) {
	for i, x := range m.order {
		if x == id {
			m.tabIdx = i
			m.focus = fMain
			m.checkSelect()
			return
		}
	}
}

func (m *Model) clickTab(x int) {
	for _, h := range m.tabHits {
		if x >= h[0] && x < h[1] {
			m.tabIdx = h[2]
		}
	}
}
