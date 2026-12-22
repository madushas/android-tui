package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// planModal shows what a mutation will run and change before it is applied. Long plans scroll,
// so the footer and the lines around it are never silently lost.
type planModal struct {
	title string
	lines []core.PlanLine
	run   cont
	top   int
	page  int
}

func (p *planModal) update(m *Model, msg tea.Msg) (bool, cont) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return false, nil
	}
	switch k.String() {
	case "enter":
		return true, p.run
	case "esc", "ctrl+c":
		return true, nil
	case "down", "j":
		p.top++
	case "up", "k":
		p.top = max(0, p.top-1)
	case "pgdown", " ":
		p.top += max(1, p.page)
	case "pgup":
		p.top = max(0, p.top-max(1, p.page))
	}
	return false, nil
}

func (p *planModal) view(w, h int) []string {
	iw := min(w-6, max(64, sw(p.title)+8))
	var all []string
	for _, l := range p.lines {
		cur := l.Current
		if !l.Exists {
			cur = "∅"
		}
		one := ""
		if !l.Reversible {
			one = "  (one-shot)"
		}
		all = append(all, " "+sDim.Render("$ ")+clipS(l.Command, iw-4)+one,
			"     "+sDim.Render(cur+" → ")+orStr(l.Next, "∅"))
	}
	avail := max(2, h-3) // the frame's two border rows and one row of slack
	p.page = avail
	p.top = max(0, min(p.top, len(all)-avail))
	win := all
	if len(all) > avail {
		win = all[p.top:min(len(all), p.top+avail)]
	}
	foot := "Enter applies · Esc cancels"
	if len(all) > avail {
		foot = fmt.Sprintf("%d-%d/%d · %s · PgUp/PgDn", p.top+1, p.top+len(win), len(all), foot)
	}
	return frame(" Plan · "+p.title+" ", padAll(win, iw), iw+2, foot, false)
}

// plan asks first: it shows the lines and runs cont only on Enter.
func (m *Model) plan(title string, lines []core.PlanLine, run cont) {
	m.push(&planModal{title: title, lines: lines, run: run})
}

// planJob builds the plan off the UI goroutine (every line reads the device) and shows it when ready,
// so a slow or wedged device can never freeze the interface just to draw a confirmation.
func (m *Model) planJob(title string, build func() []core.PlanLine, run cont) tea.Cmd {
	return m.job("plan "+title, true, func() cont {
		lines := build()
		return func(m *Model) tea.Cmd {
			m.plan(title, lines, run)
			return nil
		}
	})
}
