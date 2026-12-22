package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// commandBar is the `:` prompt: it completes over the action registry and runs the chosen action.
type commandBar struct {
	ed    *lineEdit
	sel   int
	cands []action
}

func newCommandBar() *commandBar { return &commandBar{ed: newEdit("")} }

// match ranks the actions by fuzzy score over "group title" (best first).
func (c *commandBar) match(m *Model) []action {
	q := strings.TrimSpace(c.ed.text())
	type scored struct {
		a action
		s int
	}
	var ss []scored
	for _, a := range m.actions() {
		if q == "" {
			ss = append(ss, scored{a, 0})
			continue
		}
		if s, ok := fuzzy(q, a.group+" "+a.title); ok {
			ss = append(ss, scored{a, s})
		}
	}
	sort.SliceStable(ss, func(i, j int) bool { return ss[i].s > ss[j].s })
	out := make([]action, len(ss))
	for i, x := range ss {
		out[i] = x.a
	}
	return out
}

// commandKey handles one key while the bar is open: navigate, run or close; anything else edits the query.
func (m *Model) commandKey(k tea.KeyMsg) tea.Cmd {
	c := m.cmd
	if c == nil {
		return nil
	}
	switch k.String() {
	case "esc", "ctrl+c":
		m.cmd = nil
		return nil
	case "up", "shift+tab":
		c.sel = max(0, c.sel-1)
		return nil
	case "down", "tab":
		c.sel = min(max(0, len(c.cands)-1), c.sel+1)
		return nil
	case "enter":
		if len(c.cands) == 0 {
			return nil
		}
		a := c.cands[max(0, min(c.sel, len(c.cands)-1))]
		m.cmd = nil
		if why := m.unmet(a.req); why != "" {
			m.say(a.title + ": " + why)
			return nil
		}
		core.BumpUsage(a.group + "/" + a.title)
		return a.run(m)
	}
	if c.ed.key(k) {
		c.cands, c.sel = c.match(m), 0
	}
	return nil
}

// view draws the completions bottom-up (best match closest to the prompt) and the prompt line itself.
func (c *commandBar) view(w int) []string {
	var out []string
	for i := min(8, len(c.cands)) - 1; i >= 0; i-- {
		a := c.cands[i]
		line := fmt.Sprintf("%-9s %s", a.group, a.title)
		if i == c.sel {
			out = append(out, sSel.Render(fit(" "+line, w)))
		} else {
			out = append(out, sDim.Render(clipS(" "+line, w)))
		}
	}
	return append(out, fit(" "+sAcc.Render(":")+" "+c.ed.render(w-3, true), w))
}
