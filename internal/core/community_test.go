package core

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportCommunityDebloat(t *testing.T) {
	old := ConfDir
	ConfDir = t.TempDir()
	defer func() { ConfDir = old }()

	dir := t.TempDir()
	uad := `{
  "com.example.bloat": {"list":"Oem","description":"Preinstalled bloat app.\nSecond line.","removal":"Recommended"},
  "com.example.extra": {"list":"Oem","description":"May break widgets.","removal":"Advanced","warning":"Review"},
  "com.example.core": {"list":"Aosp","description":"Bootloops.","removal":"Unsafe"},
  "../escape": {"list":"Oem","description":"bad","removal":"Recommended"}
}`
	file := filepath.Join(dir, "uad_lists.json")
	if err := os.WriteFile(file, []byte(uad), 0o644); err != nil {
		t.Fatal(err)
	}
	sum, err := ImportCommunityDebloat(file, "UAD")
	if err != nil {
		t.Fatal(err)
	}
	if sum.Imported != 2 || sum.SkippedUnsafe != 1 || sum.SkippedInvalid != 1 || sum.Pack != "uad" {
		t.Fatalf("summary: %+v", sum)
	}
	b, err := os.ReadFile(sum.File)
	if err != nil {
		t.Fatal(err)
	}
	var p Pack
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	if p.Pack != "uad" || len(p.Debloat) != 2 {
		t.Fatalf("pack: %+v", p)
	}
	by := map[string]DebloatEntry{}
	for _, d := range p.Debloat {
		by[d.Pkg] = d
	}
	if e := by["com.example.bloat"]; e.Risk != "caution" || e.Label != "Preinstalled bloat app." || !strings.Contains(e.Why, "Recommended") {
		t.Fatalf("bloat entry: %+v", e)
	}
	if e := by["com.example.extra"]; e.Risk != "risky" || !strings.Contains(e.Why, "Review") {
		t.Fatalf("extra entry: %+v", e)
	}
	if _, exists := by["com.example.core"]; exists {
		t.Fatal("unsafe entry was imported")
	}
	// Muntashir-style array list also works, and a folder merges files.
	arrDir := t.TempDir()
	arr := `[
		{"id":"com.example.array","label":"Array App","description":"From array","removal":"Expert"},
		{"id":"com.example.delete","label":"Delete App","removal":"delete"},
		{"id":"com.example.caution","label":"Caution App","removal":"caution"},
		{"id":"com.example.unsafe2","label":"Unsafe App","removal":"unsafe"}
	]`
	if err := os.WriteFile(filepath.Join(arrDir, "oem.json"), []byte(arr), 0o644); err != nil {
		t.Fatal(err)
	}
	sum2, err := ImportCommunityDebloat(arrDir, "other")
	if err != nil || sum2.Imported != 3 || sum2.SkippedUnsafe != 1 {
		t.Fatalf("array import: %+v %v", sum2, err)
	}
}

func TestFetchCommunityList(t *testing.T) {
	old := ConfDir
	ConfDir = t.TempDir()
	defer func() { ConfDir = old }()
	payload := `{"com.example.remote":{"description":"Remote bloat","removal":"Recommended"}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()
	sum, err := FetchCommunityList(CommunityList{ID: "test", Pack: "test-pack", URLs: []string{srv.URL}})
	if err != nil {
		t.Fatal(err)
	}
	if sum.Imported != 1 || sum.Pack != "test-pack" || !exists(sum.File) {
		t.Fatalf("fetch summary: %+v", sum)
	}
	// Progress variant reports download steps and can be cancelled.
	var events int
	_, err = FetchCommunityListProgress(CommunityList{ID: "test2", Pack: "test-pack2", URLs: []string{srv.URL}},
		func(string, bool) { events++ }, func() bool { return true })
	if err == nil || events == 0 {
		t.Fatalf("cancelled fetch should fail after emitting progress: err=%v events=%d", err, events)
	}
	// Remove only removes known downloaded community packs.
	uadFile := filepath.Join(ConfDir, "packs", "community-uad.json")
	if err := WritePrivate(uadFile, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	removed, err := RemoveCommunityPacks()
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) != 1 || removed[0] != "uad" || exists(uadFile) {
		t.Fatalf("unexpected removal: %v, exists=%v", removed, exists(uadFile))
	}
	if !exists(sum.File) {
		t.Fatal("removal must not touch unrelated user packs")
	}
}
