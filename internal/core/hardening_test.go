package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDozeWriteScriptQuotesPackage(t *testing.T) {
	o := Op{Kind: "doze", Pkg: "com.x;reboot"}
	got := o.writeScript("S", "whitelisted")
	if !strings.Contains(got, "whitelist +'com.x;reboot'") || strings.Contains(got, "whitelist +com.x;reboot") {
		t.Fatalf("doze package not quoted: %q", got)
	}
	got = o.writeScript("S", "none")
	if !strings.Contains(got, "whitelist -'com.x;reboot'") {
		t.Fatalf("doze removal not quoted: %q", got)
	}
}

func TestSetImageDoesNotWipeWhenConfigWriteFails(t *testing.T) {
	oldHome, oldSDK := AVDHome, SDK
	defer func() { AVDHome, SDK = oldHome, oldSDK }()
	root := t.TempDir()
	AVDHome = filepath.Join(root, "avd")
	SDK = filepath.Join(root, "sdk")
	avdDir := filepath.Join(AVDHome, "demo.avd")
	imgDir := filepath.Join(SDK, "system-images", "android-34", "default", "x86_64")
	for _, d := range []string{avdDir, imgDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cfg := filepath.Join(avdDir, "config.ini")
	if err := os.WriteFile(cfg, []byte("AvdId=demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	userdata := filepath.Join(avdDir, "userdata-qemu.img")
	if err := os.WriteFile(userdata, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(AVDHome, "demo.ini"), []byte("path="+avdDir+"\ntarget=android-33\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(avdDir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(avdDir, 0o755) }()
	ok, msg := SetImage("demo", "system-images/android-34/default/x86_64")
	if ok || !strings.Contains(msg, "could not") {
		t.Fatalf("expected failure, got ok=%v msg=%q", ok, msg)
	}
	if !exists(userdata) {
		t.Fatal("user data was wiped even though the image switch failed")
	}
}

func TestImportDirRejectsUnsafeMetadata(t *testing.T) {
	oldSDK := SDK
	defer func() { SDK = oldSDK }()
	root := t.TempDir()
	SDK = filepath.Join(root, "sdk")
	src := filepath.Join(root, "src")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	props := "AndroidVersion.ApiLevel=../../outside\nSystemImage.TagId=default\nSystemImage.Abi=x86_64\n"
	if err := os.WriteFile(filepath.Join(src, "source.properties"), []byte(props), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, _, _ := ImportDir(src, func(string, bool) {}, nil); ok {
		t.Fatal("unsafe metadata was accepted")
	}
	if exists(filepath.Join(root, "outside")) {
		t.Fatal("ImportDir escaped the SDK")
	}
}

func TestDeleteImageRejectsTraversal(t *testing.T) {
	oldSDK := SDK
	defer func() { SDK = oldSDK }()
	root := t.TempDir()
	SDK = filepath.Join(root, "sdk")
	sentinel := filepath.Join(root, "sentinel")
	if err := os.WriteFile(sentinel, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, _ := DeleteImage("system-images/../../sentinel"); ok {
		t.Fatal("traversal path was deleted")
	}
	if !exists(sentinel) {
		t.Fatal("sentinel file outside SDK was removed")
	}
}

func TestWritePrivateTightensExistingDirectory(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "snapshots")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WritePrivate(filepath.Join(dir, "x.json"), []byte("x")); err != nil {
		t.Fatal(err)
	}
	if m := modeOf(t, dir); m != 0o700 {
		t.Fatalf("directory mode %o, want 700", m)
	}
}

func TestSnapshotFilesDoNotCollideWithinSecond(t *testing.T) {
	_, p := setup(t)
	a, err := TakeSnapshot(p, "one", false)
	if err != nil {
		t.Fatal(err)
	}
	b, err := TakeSnapshot(p, "two", false)
	if err != nil {
		t.Fatal(err)
	}
	if a.File == b.File {
		t.Fatalf("two snapshots shared a filename: %s", a.File)
	}
	if !exists(a.File) || !exists(b.File) {
		t.Fatal("snapshot files missing")
	}
	d1, err := SaveDebloatSnapshot(p, []string{"com.example.a"}, "one")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := SaveDebloatSnapshot(p, []string{"com.example.b"}, "two")
	if err != nil {
		t.Fatal(err)
	}
	if d1.File == d2.File {
		t.Fatalf("two debloat snapshots shared a filename: %s", d1.File)
	}
}

func TestCorruptJournalIsNotSilentlyOverwritten(t *testing.T) {
	old := DataDir
	DataDir = t.TempDir()
	defer func() { DataDir = old }()
	if err := os.WriteFile(journalPath(), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := appendJournal(JEntry{ID: 1, Serial: "S"}); err == nil {
		t.Fatal("append to a corrupt journal must fail")
	}
	if b, _ := os.ReadFile(journalPath()); string(b) != "{broken" {
		t.Fatalf("corrupt journal was overwritten: %q", b)
	}
}

func TestPresetOffUsesConfiguredOffValue(t *testing.T) {
	f, p := setup(t)
	tw := findTweak(t, "anim.scale")
	es := ApplyTweak(p, tw, "off")
	if len(es) == 0 || es[0].Err != "" {
		t.Fatalf("apply failed: %+v", es)
	}
	if got := f.kv["settings/global/window_animation_scale"]; got != "1.0" {
		t.Fatalf("preset off wrote %q, want 1.0", got)
	}
}
