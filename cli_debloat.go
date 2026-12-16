package main

import (
	"fmt"
	"os"

	"github.com/madushas/android-tui/internal/core"
)

// cliDebloat handles `android-tui debloat import <file|dir> [pack]` and
// `android-tui debloat download [uad|muntashir|all]`.
func cliDebloat(args []string) int {
	if len(args) < 1 {
		return fail("usage: android-tui debloat import <uad-or-debloat-list.json|folder> [pack-name]\n       android-tui debloat download [uad|muntashir|all]")
	}
	switch args[0] {
	case "import":
		if len(args) < 2 {
			return fail("usage: android-tui debloat import <uad-or-debloat-list.json|folder> [pack-name]")
		}
		pack := "community"
		if len(args) >= 3 {
			pack = args[2]
		}
		sum, err := core.ImportCommunityDebloat(args[1], pack)
		if err != nil {
			return fail("%v", err)
		}
		fmt.Printf("imported %d package(s) into pack %q (%d file(s), skipped %d unsafe, %d invalid)\n  %s\n",
			sum.Imported, sum.Pack, sum.Files, sum.SkippedUnsafe, sum.SkippedInvalid, sum.File)
		fmt.Println("The list is stored only in your user config; it is not bundled with android-tui.")
		return 0
	case "download":
		target := "all"
		if len(args) >= 2 {
			target = args[1]
		}
		var lists []core.CommunityList
		if target == "all" {
			lists = core.CommunityLists
		} else if l, ok := core.FindCommunityList(target); ok {
			lists = []core.CommunityList{l}
		} else {
			return fail("unknown community list %q (use: uad, muntashir, all)", target)
		}
		code := 0
		for _, l := range lists {
			sum, err := core.FetchCommunityList(l)
			if err != nil {
				fmt.Fprintf(os.Stderr, "android-tui: %s: %v\n", l.ID, err)
				code = 1
				continue
			}
			fmt.Printf("%s: imported %d package(s) into %q (skipped %d unsafe, %d invalid)\n  %s\n",
				l.ID, sum.Imported, sum.Pack, sum.SkippedUnsafe, sum.SkippedInvalid, sum.File)
		}
		if code == 0 {
			fmt.Println("Community lists are stored only in your user config; they are not bundled with android-tui.")
		}
		return code
	default:
		return fail("usage: android-tui debloat import <file|dir> [pack]  |  debloat download [uad|muntashir|all]")
	}
}
