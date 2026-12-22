package ui

import (
	"strings"
	"testing"

	"github.com/madushas/android-tui/internal/core"
)

func TestChooseModalEmptyState(t *testing.T) {
	c := &chooseModal{title: "Pick", items: []item{{text: "alpha"}}, flt: newEdit("zzz"), marks: map[int]bool{}}
	body := strings.Join(c.view(80, 20), "\n")
	if !strings.Contains(body, "no matches") || !strings.Contains(body, "/ filter") {
		t.Fatalf("empty chooser lacks guidance:\n%s", body)
	}
}

func TestDebloatPackTitleAndFooter(t *testing.T) {
	m := New()
	d := newDebloat().(*debloatTab)
	d.ents = []core.DebloatEntry{
		{Pkg: "com.example.a", Label: "Example A", Risk: "caution", Why: "test", Pack: "uad", PackTitle: "UAD-NG debloat list"},
		{Pkg: "com.example.b", Label: "Example B", Risk: "risky", Why: "test", Pack: "uad", PackTitle: "UAD-NG debloat list"},
	}
	d.marks["com.example.a"] = true
	d.lw = 90
	rows := d.buildRows(m)
	if len(rows) < 2 || !rows[0].hdr || !strings.Contains(rows[0].text, "UAD-NG debloat list") {
		t.Fatalf("pack header not titled: %+v", rows)
	}
	if got := d.Footer(); !strings.Contains(got, "2 installed") || !strings.Contains(got, "1 marked") {
		t.Fatalf("footer: %q", got)
	}
}
