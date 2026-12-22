package core

// PlanLine is one step of a mutation's plan: the command that would run and what it changes.
type PlanLine struct {
	Op         Op
	Command    string
	Current    string
	Next       string
	Exists     bool
	Reversible bool
}

// PlanOp describes what applying o (or unsetting it) would do, without changing anything.
func PlanOp(serial string, o Op, val string, unset bool) PlanLine {
	o = o.resolved(serial)
	cur, ex, _ := o.Read(serial)
	cmd, next := o.writeScript(serial, val), val
	if unset {
		cmd, next = o.unsetScript(serial), ""
	}
	return PlanLine{Op: o, Command: cmd, Current: cur, Exists: ex, Next: next,
		Reversible: !(o.Kind == "cleanup" || (o.Kind == "shell" && o.Undo == ""))}
}

// PlanTweak is the plan of applying a tweak in a mode ("on", "off" or a preset value).
func PlanTweak(p *Profile, t Tweak, mode string) []PlanLine {
	var out []PlanLine
	for _, o := range t.Ops {
		v, unset := modeVal(t, o, mode)
		out = append(out, PlanOp(p.Serial, o, v, unset))
	}
	return out
}
