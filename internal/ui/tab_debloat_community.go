package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/madushas/android-tui/internal/core"
)

type communityResult struct {
	done    []string
	failed  []string
	total   int
	unsafe  int
	invalid int
}

// communityMenu lets the user download a maintained community debloat list into their user packs.
func (d *debloatTab) communityMenu(m *Model) tea.Cmd {
	lists := core.CommunityLists
	names := make([]string, 0, len(lists)+2)
	for _, l := range lists {
		names = append(names, fmt.Sprintf("%s  ·  %s", l.Title, l.License))
	}
	names = append(names, "Download all community lists", "Remove downloaded community packs")
	m.choose("Community debloat lists", names, func(m *Model, i int) tea.Cmd {
		if i == len(lists)+1 {
			return d.removeCommunity(m)
		}
		selected := lists
		if i < len(lists) {
			selected = []core.CommunityList{lists[i]}
		}
		m.push(newWork("Community debloat list", true, func(emit core.Emit, cancelled func() bool) any {
			res := communityResult{}
			for _, l := range selected {
				if cancelled() {
					res.failed = append(res.failed, "cancelled")
					break
				}
				emit("→ "+l.Title+"  ("+l.License+")", false)
				sum, err := core.FetchCommunityListProgress(l, emit, cancelled)
				if err != nil {
					res.failed = append(res.failed, l.ID+": "+err.Error())
					continue
				}
				res.total += sum.Imported
				res.unsafe += sum.SkippedUnsafe
				res.invalid += sum.SkippedInvalid
				res.done = append(res.done, fmt.Sprintf("%s: %d packages", l.ID, sum.Imported))
				emit(fmt.Sprintf("✓ imported %d package(s) into %s", sum.Imported, sum.Pack), false)
			}
			return res
		}, func(m *Model, v any) tea.Cmd {
			res, _ := v.(communityResult)
			d.loaded = false
			if len(res.failed) > 0 {
				msg := "community lists: " + strings.Join(res.failed, "; ")
				if len(res.done) > 0 {
					msg = strings.Join(res.done, "; ") + " · " + msg
				}
				m.report(false, msg)
			} else {
				m.report(true, fmt.Sprintf("community lists: %d packages imported (%d unsafe skipped, %d invalid skipped) — %s",
					res.total, res.unsafe, res.invalid, strings.Join(res.done, "; ")))
			}
			if m.tgt().online() && m.profile() != nil {
				return d.Tick(m)
			}
			return nil
		}))
		return nil
	})
	return nil
}

func (d *debloatTab) removeCommunity(m *Model) tea.Cmd {
	m.confirm("Remove downloaded community packs from your user config?\nBuilt-in packs are not affected.", false, func(m *Model) tea.Cmd {
		removed, err := core.RemoveCommunityPacks()
		d.loaded = false
		if err != nil {
			m.report(false, "remove community packs: "+err.Error())
			return nil
		}
		if len(removed) == 0 {
			m.say("no downloaded community packs found")
		} else {
			m.report(true, "removed community packs: "+strings.Join(removed, ", "))
		}
		if m.tgt().online() && m.profile() != nil {
			return d.Tick(m)
		}
		return nil
	})
	return nil
}
