package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// `:` opens the command bar; typing filters the action registry, Enter runs the top match, Esc closes.
func TestCommandBarOpensCompletesRuns(t *testing.T) {
	old := core.DataDir
	core.DataDir = t.TempDir() // BumpUsage writes here; keep the real user state untouched
	defer func() { core.DataDir = old }()
	m := New()
	m.focus, m.w, m.h = fMain, 120, 40
	m.handleKey(runeKey(":"))
	if m.cmd == nil {
		t.Fatal(": must open the command bar")
	}
	for _, r := range "refresh" {
		m.commandKey(runeKey(string(r)))
	}
	if len(m.cmd.cands) == 0 || !strings.Contains(strings.ToLower(m.cmd.cands[0].title), "refresh") {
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
