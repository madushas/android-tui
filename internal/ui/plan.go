package ui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// planModal shows what a mutation will run and change before it is applied.
type planModal struct {
	title string
	lines []core.PlanLine
	run   cont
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
	}
	return false, nil
}

func (p *planModal) view(w, _ int) []string {
	iw := min(w-6, max(64, sw(p.title)+8))
	var body []string
	for _, l := range p.lines {
		cur := l.Current
		if !l.Exists {
			cur = "∅"
		}
		one := ""
		if !l.Reversible {
			one = "  (one-shot)"
		}
		body = append(body, " "+sDim.Render("$ ")+clipS(l.Command, iw-4)+one)
		body = append(body, "     "+sDim.Render(cur+" → ")+orStr(l.Next, "∅"))
	}
	body = append(body, "", " "+sAccB.Render("Enter applies · Esc cancels"))
	return frame(" Plan · "+p.title+" ", padAll(body, iw), iw+2, "", false)
}

// plan asks first: it shows the lines and runs cont only on Enter.
func (m *Model) plan(title string, lines []core.PlanLine, run cont) {
	m.push(&planModal{title: title, lines: lines, run: run})
}
