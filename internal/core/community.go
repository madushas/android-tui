package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// communityEntry is one item from a UAD-NG/Muntashir style debloat list.
type communityEntry struct {
	ID          string   `json:"id"`
	List        string   `json:"list"`
	Description string   `json:"description"`
	Removal     string   `json:"removal"`
	Label       string   `json:"label"`
	Warning     string   `json:"warning"`
	Tags        []string `json:"tags"`
}

// CommunityList is a downloadable upstream debloat list. The lists are fetched only on request and
// stored in the user's config; they are never bundled or redistributed by android-tui.
type CommunityList struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	License string   `json:"license"`
	Pack    string   `json:"pack"`
	URLs    []string `json:"urls"`
}

var CommunityLists = []CommunityList{
	{
		ID: "uad", Title: "UAD-NG debloat list", License: "GPL-3.0", Pack: "community-uad",
		URLs: []string{"https://raw.githubusercontent.com/Universal-Debloater-Alliance/universal-android-debloater-next-generation/main/resources/assets/uad_lists.json"},
	},
	{
		ID: "muntashir", Title: "Muntashir Android Debloat List", License: "AGPL-3.0", Pack: "community-muntashir",
		URLs: []string{
			"https://raw.githubusercontent.com/MuntashirAkon/android-debloat-list/master/aosp.json",
			"https://raw.githubusercontent.com/MuntashirAkon/android-debloat-list/master/carrier.json",
			"https://raw.githubusercontent.com/MuntashirAkon/android-debloat-list/master/google.json",
			"https://raw.githubusercontent.com/MuntashirAkon/android-debloat-list/master/misc.json",
			"https://raw.githubusercontent.com/MuntashirAkon/android-debloat-list/master/oem.json",
		},
	},
}

func FindCommunityList(id string) (CommunityList, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, l := range CommunityLists {
		if l.ID == id {
			return l, true
		}
	}
	return CommunityList{}, false
}

// ImportSummary reports what ImportCommunityDebloat wrote.
type ImportSummary struct {
	Pack           string
	File           string
	Files          int
	Imported       int
	SkippedUnsafe  int
	SkippedInvalid int
}

type communityFile struct {
	name string
	data []byte
}

func parseCommunityJSON(b []byte) ([]communityEntry, error) {
	t := bytes.TrimSpace(b)
	if len(t) == 0 {
		return nil, nil
	}
	switch t[0] {
	case '[':
		var arr []communityEntry
		if err := json.Unmarshal(t, &arr); err != nil {
			return nil, err
		}
		return arr, nil
	case '{':
		var m map[string]communityEntry
		if err := json.Unmarshal(t, &m); err != nil {
			return nil, err
		}
		out := make([]communityEntry, 0, len(m))
		for id, e := range m {
			if e.ID == "" {
				e.ID = id
			}
			out = append(out, e)
		}
		sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
		return out, nil
	default:
		return nil, fmt.Errorf("not a JSON debloat list")
	}
}

func communityRisk(removal string) (risk string, ok bool) {
	switch strings.ToLower(strings.TrimSpace(removal)) {
	case "recommended", "delete", "replace": // UAD-NG + Muntashir "can remove/replace"
		return "caution", true // keep bulk "mark all safe" from selecting an imported list
	case "advanced", "expert", "caution":
		return "risky", true
	default:
		return "", false
	}
}

func communityLabel(e communityEntry) string {
	if l := strings.TrimSpace(e.Label); l != "" {
		return Clip(l, 42)
	}
	desc := strings.TrimSpace(strings.SplitN(e.Description, "\n", 2)[0])
	if desc != "" {
		return Clip(desc, 42)
	}
	parts := strings.Split(e.ID, ".")
	return parts[len(parts)-1]
}

func communityWhy(e communityEntry) string {
	var bits []string
	if r := strings.TrimSpace(e.Removal); r != "" {
		bits = append(bits, r)
	}
	if w := strings.TrimSpace(e.Warning); w != "" {
		bits = append(bits, "warning: "+w)
	}
	if d := strings.TrimSpace(e.Description); d != "" {
		bits = append(bits, d)
	}
	text := strings.Join(strings.Fields(strings.Join(bits, " — ")), " ")
	return Clip(text, 180)
}

func communityPackName(pack string) string {
	pack = SafeName(strings.ToLower(strings.TrimSpace(pack)))
	if pack == "device" || pack == "" {
		return "community"
	}
	return pack
}

func importCommunityFiles(files []communityFile, pack string) (ImportSummary, error) {
	pack = communityPackName(pack)
	sum := ImportSummary{Pack: pack, Files: len(files)}
	byPkg := map[string]DebloatEntry{}
	for _, f := range files {
		ents, err := parseCommunityJSON(f.data)
		if err != nil {
			return sum, fmt.Errorf("%s: %w", f.name, err)
		}
		for _, e := range ents {
			e.ID = strings.TrimSpace(e.ID)
			if e.ID == "" || !IsPackageName(e.ID) {
				sum.SkippedInvalid++
				continue
			}
			risk, ok := communityRisk(e.Removal)
			if !ok {
				sum.SkippedUnsafe++
				continue
			}
			if _, seen := byPkg[e.ID]; seen {
				continue
			}
			byPkg[e.ID] = DebloatEntry{Pkg: e.ID, Label: communityLabel(e), Risk: risk, Why: communityWhy(e)}
		}
	}
	entries := make([]DebloatEntry, 0, len(byPkg))
	for _, e := range byPkg {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Pkg < entries[j].Pkg })
	sum.Imported = len(entries)
	if sum.Imported == 0 {
		return sum, fmt.Errorf("no importable packages found in %d file(s)", len(files))
	}
	p := Pack{Pack: pack, Title: "Community debloat (" + pack + ")", Tweaks: []Tweak{}, Debloat: entries}
	b, err := json.MarshalIndent(p, "", " ")
	if err != nil {
		return sum, err
	}
	dir := filepath.Join(ConfDir, "packs")
	MkdirPrivate(dir)
	sum.File = filepath.Join(dir, pack+".json")
	if err := WritePrivate(sum.File, append(b, '\n')); err != nil {
		return sum, err
	}
	return sum, nil
}

// ImportCommunityDebloat converts a UAD-NG or Muntashir JSON list (file or folder of JSON files)
// into a user-local pack under ~/.config/android-tui/packs/. Unsafe entries are never imported.
func ImportCommunityDebloat(src, pack string) (ImportSummary, error) {
	var paths []string
	if st, err := os.Stat(src); err != nil {
		return ImportSummary{Pack: communityPackName(pack)}, err
	} else if st.IsDir() {
		paths, _ = filepath.Glob(filepath.Join(src, "*.json"))
		sort.Strings(paths)
	} else {
		paths = []string{src}
	}
	if len(paths) == 0 {
		return ImportSummary{Pack: communityPackName(pack)}, fmt.Errorf("no .json debloat list files found in %s", src)
	}
	files := make([]communityFile, 0, len(paths))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return ImportSummary{Pack: communityPackName(pack)}, err
		}
		files = append(files, communityFile{name: p, data: b})
	}
	return importCommunityFiles(files, pack)
}

// FetchCommunityList downloads one upstream list on demand and imports it into the user's packs.
func FetchCommunityList(list CommunityList) (ImportSummary, error) {
	return FetchCommunityListProgress(list, nil, nil)
}

// FetchCommunityListProgress is FetchCommunityList with streaming progress and cancellation.
func FetchCommunityListProgress(list CommunityList, emit Emit, cancelled func() bool) (ImportSummary, error) {
	sum := ImportSummary{Pack: communityPackName(list.Pack)}
	if len(list.URLs) == 0 {
		return sum, fmt.Errorf("%s has no download URLs", list.ID)
	}
	if emit == nil {
		emit = func(string, bool) {}
	}
	tmp, err := os.MkdirTemp("", "android-tui-community-")
	if err != nil {
		return sum, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	files := make([]communityFile, 0, len(list.URLs))
	for i, u := range list.URLs {
		short := u
		if len(short) > 72 {
			short = short[:69] + "…"
		}
		emit("↓ "+short, false)
		if cancelled != nil && cancelled() {
			return sum, fmt.Errorf("cancelled")
		}
		dest := filepath.Join(tmp, fmt.Sprintf("%d.json", i))
		if _, err := Download(u, dest, emit, cancelled); err != nil {
			return sum, fmt.Errorf("%s: %w", u, err)
		}
		b, err := os.ReadFile(dest)
		if err != nil {
			return sum, err
		}
		files = append(files, communityFile{name: u, data: b})
	}
	return importCommunityFiles(files, list.Pack)
}

// RemoveCommunityPacks deletes every downloaded community pack from the user's config.
func RemoveCommunityPacks() ([]string, error) {
	var removed []string
	for _, l := range CommunityLists {
		p := filepath.Join(ConfDir, "packs", communityPackName(l.Pack)+".json")
		if err := os.Remove(p); err == nil {
			removed = append(removed, l.ID)
		} else if !os.IsNotExist(err) {
			return removed, err
		}
	}
	return removed, nil
}
