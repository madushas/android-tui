package core

import (
	"strings"
	"testing"
)

// A plan describes exactly what a mutation would do, without doing it.
func TestPlanOpDescribesTheChange(t *testing.T) {
	f, p := setup(t)
	f.kv["settings/global/window_animation_scale"] = "1.0"
	pl := PlanOp(p.Serial, Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "0.5", false)
	if pl.Current != "1.0" || !pl.Exists || pl.Next != "0.5" || !pl.Reversible {
		t.Fatalf("plan: %+v", pl)
	}
	if !strings.Contains(pl.Command, "settings put global window_animation_scale 0.5") {
		t.Fatalf("command: %q", pl.Command)
	}
	if f.kv["settings/global/window_animation_scale"] != "1.0" {
		t.Fatal("planning must not change the device")
	}
	if u := PlanOp(p.Serial, Op{Kind: "setting", NS: "global", Key: "window_animation_scale"}, "", true); u.Next != "" || !strings.Contains(u.Command, "settings delete") {
		t.Fatalf("unset plan: %+v", u)
	}
}
