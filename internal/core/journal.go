package core

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// JEntry is one journalled change. Prev/PrevExists are what the device had before.
type JEntry struct {
	ID         int64     `json:"id"`
	TS         time.Time `json:"ts"`
	Serial     string    `json:"serial"`
	Model      string    `json:"model"`
	Group      string    `json:"group"`
	Title      string    `json:"title"`
	Op         Op        `json:"op"`
	NS         string    `json:"ns,omitempty"` // resolved settings namespace
	Prev       string    `json:"prev"`
	PrevExists bool      `json:"prev_exists"`
	New        string    `json:"new"`
	NewUnset   bool      `json:"new_unset,omitempty"`
	Verified   bool      `json:"verified"`
	Reverted   bool      `json:"reverted,omitempty"`
	Irrev      bool      `json:"irreversible,omitempty"`
	Err        string    `json:"err,omitempty"`
}

func (e JEntry) Describe() string {
	o := e.Op
	what := o.Key
	switch o.Kind {
	case "appops":
		what = o.Pkg + " " + o.Op
	case "bucket", "pkg", "doze":
		what = o.Pkg
	case "wm":
		what = "wm " + o.Op
	case "shell", "cleanup":
		what = strings.TrimSpace(orDefault(o.Cmd, o.Key))
	}
	ns := e.NS
	if ns == "" {
		ns = o.NS
	}
	if ns != "" && (o.Kind == "setting" || o.Kind == "device_config") {
		what = ns + "/" + what
	}
	prev := e.Prev
	if !e.PrevExists {
		prev = "∅"
	}
	nv := e.New
	if e.NewUnset {
		nv = "∅"
	}
	if e.Irrev {
		return fmt.Sprintf("%s: %s  (one-shot)", o.Kind, what)
	}
	return fmt.Sprintf("%s: %s  %s → %s", o.Kind, what, prev, nv)
}

var jMu sync.Mutex

func journalPath() string { return filepath.Join(DataDir, "journal.json") }

func loadJournalLocked() ([]JEntry, error) {
	var es []JEntry
	b, err := os.ReadFile(journalPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read journal: %w", err)
	}
	if err := json.Unmarshal(b, &es); err != nil {
		return nil, fmt.Errorf("journal is unreadable: %w", err)
	}
	return es, nil
}

func saveJournalLocked(es []JEntry) error {
	MkdirPrivate(DataDir)
	b, err := json.MarshalIndent(es, "", " ")
	if err != nil {
		return fmt.Errorf("encode journal: %w", err)
	}
	if err := WritePrivate(journalPath(), b); err != nil {
		return fmt.Errorf("write journal: %w", err)
	}
	return nil
}

func LoadJournal() []JEntry {
	jMu.Lock()
	defer jMu.Unlock()
	es, err := loadJournalLocked()
	if err != nil {
		Logf("err", "%v", err)
		return nil
	}
	return es
}

// lockJournal serialises read-modify-write cycles across processes (TUI + CLI) with an O_EXCL lock file.
// A lock older than 10s is treated as stale (a crashed process) and taken over. If the lock cannot be
// obtained within ~4s we proceed unlocked rather than lose the record of a change already made on the device.
func lockJournal() func() {
	MkdirPrivate(DataDir)
	lp := journalPath() + ".lock"
	for i := 0; i < 200; i++ {
		if f, err := os.OpenFile(lp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(lp) }
		}
		if st, err := os.Stat(lp); err == nil && time.Since(st.ModTime()) > 10*time.Second {
			_ = os.Remove(lp)
			continue
		}
		time.Sleep(20 * time.Millisecond)
	}
	return func() {}
}

func appendJournal(es ...JEntry) error {
	jMu.Lock()
	defer jMu.Unlock()
	defer lockJournal()()
	old, err := loadJournalLocked()
	if err != nil {
		return err
	}
	return saveJournalLocked(append(old, es...))
}

func markReverted(ids map[int64]bool) error {
	jMu.Lock()
	defer jMu.Unlock()
	defer lockJournal()()
	es, err := loadJournalLocked()
	if err != nil {
		return err
	}
	for i := range es {
		if ids[es[i].ID] {
			es[i].Reverted = true
		}
	}
	return saveJournalLocked(es)
}

// RevertToPoint undoes every live entry of the device that comes after id in the journal, newest first.
// It is the "restore the device to this point in time" action of the timeline.
func RevertToPoint(serial string, id int64) (done, failed int, msgs []string) {
	es := LoadJournal()
	idx := -1
	for i, e := range es {
		if e.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return 0, 0, []string{"entry not found in the journal"}
	}
	for i := len(es) - 1; i > idx; i-- {
		e := es[i]
		if e.Serial != serial || e.Reverted || e.Irrev {
			continue
		}
		if ok, m := RevertEntry(e); ok {
			done++
		} else {
			failed++
			msgs = append(msgs, e.Title+": "+m)
		}
	}
	return
}

var idSeq int64

// newID is unique per process even when called from several goroutines (atomic counter + clock).
func newID() int64 {
	return time.Now().UnixNano() + atomic.AddInt64(&idSeq, 1)
}

// ───────────────────────────── apply / revert ─────────────────────────────
