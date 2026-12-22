package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

// The journal lists newest first and separates journal groups; U reverts to the selected point.
func TestJournalTimeline(t *testing.T) {
	old := core.DataDir
	core.DataDir = t.TempDir()
	defer func() { core.DataDir = old }()
	es := []core.JEntry{
		{ID: 1, TS: time.Unix(1000, 0), Serial: "TEST-DEVICE-001", Group: "g-old", Title: "Older"},
		{ID: 2, TS: time.Unix(2000, 0), Serial: "TEST-DEVICE-001", Group: "g-new", Title: "Newer"},
	}
	b, _ := json.Marshal(es)
	if err := os.WriteFile(filepath.Join(core.DataDir, "journal.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	m := New()
	m.sc.Emus = []core.Emu{{Name: "E", State: "running", Serial: "TEST-DEVICE-001"}}
	j := newJournal().(*journalTab)
	j.Tick(m)
	j.View(m, 120, 30, true)
	if len(j.rows) != 3 || !j.rows[1].hdr {
		t.Fatalf("two groups should be separated by one header row: %+v", j.rows)
	}
	if !strings.Contains(j.rows[0].text, "Newer") {
		t.Fatalf("newest first: %q", j.rows[0].text)
	}
	j.Key(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("U")})
	if len(m.modals) != 1 {
		t.Fatal("U must ask for confirmation before reverting to a point")
	}
	if _, ok := m.modals[0].(*typedConfirmModal); !ok {
		t.Fatalf("modal: %T", m.modals[0])
	}
}
