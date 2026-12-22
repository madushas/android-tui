package core

import (
	"os"
	"path/filepath"
	"testing"
)

// The path in <avd>.ini is user-writable; destructive actions must never follow it outside the AVD home.
func TestSafeAVDDirRefusesForeignPaths(t *testing.T) {
	oldHome := AVDHome
	AVDHome = t.TempDir()
	defer func() { AVDHome = oldHome }()

	victim := t.TempDir()
	_ = os.WriteFile(filepath.Join(victim, "precious.txt"), []byte("keep"), 0o644)
	_ = os.WriteFile(filepath.Join(AVDHome, "bad.ini"), []byte("path="+victim+"\n"), 0o644)
	if ok, _ := DeleteAVD("bad"); ok {
		t.Fatal("DeleteAVD must refuse an ini path outside the AVD home")
	}
	if _, err := os.Stat(filepath.Join(victim, "precious.txt")); err != nil {
		t.Fatal("victim directory was deleted")
	}

	good := filepath.Join(AVDHome, "good.avd")
	_ = os.MkdirAll(good, 0o755)
	_ = os.WriteFile(filepath.Join(good, "config.ini"), []byte("AvdId=good\n"), 0o644)
	_ = os.WriteFile(filepath.Join(AVDHome, "good.ini"), []byte("path="+good+"\n"), 0o644)
	if p, err := SafeAVDDir("good"); err != nil || p != good {
		t.Fatalf("good AVD: %q %v", p, err)
	}
}

// Containment must survive symlinks and dot-dot paths, in both directions.
func TestSafeAVDDirRealPaths(t *testing.T) {
	oldHome := AVDHome
	AVDHome = t.TempDir()
	defer func() { AVDHome = oldHome }()

	victim := t.TempDir()
	_ = os.WriteFile(filepath.Join(AVDHome, "evi.ini"), []byte("path="+filepath.Join(AVDHome, "..", filepath.Base(victim))+"\n"), 0o644)
	if _, err := SafeAVDDir("evi"); err == nil {
		t.Fatal("a path with .. must be refused")
	}

	outside := t.TempDir()
	_ = os.MkdirAll(filepath.Join(outside, "snapshots", "default_boot"), 0o755)
	_ = os.Symlink(outside, filepath.Join(AVDHome, "link.avd"))
	_ = os.WriteFile(filepath.Join(AVDHome, "link.ini"), []byte("path="+filepath.Join(AVDHome, "link.avd")+"\n"), 0o644)
	if _, err := SafeAVDDir("link"); err == nil {
		t.Fatal("a symlinked AVD directory must be refused")
	}
	ApplyHW("link", "hw.ramSize", "4096")
	if _, err := os.Stat(filepath.Join(outside, "snapshots", "default_boot")); err != nil {
		t.Fatal("ApplyHW followed a symlinked AVD directory")
	}

	moved := t.TempDir()
	_ = os.WriteFile(filepath.Join(moved, "config.ini"), []byte("AvdId=moved\n"), 0o644)
	_ = os.WriteFile(filepath.Join(AVDHome, "moved.ini"), []byte("path="+moved+"\n"), 0o644)
	if p, err := SafeAVDDir("moved"); err != nil || p != moved {
		t.Fatalf("relocated AVD: %q %v", p, err)
	}

	realHome := t.TempDir()
	linkHome := filepath.Join(t.TempDir(), "avdhome")
	_ = os.Symlink(realHome, linkHome)
	AVDHome = linkHome
	inner := filepath.Join(realHome, "inner.avd")
	_ = os.MkdirAll(inner, 0o755)
	_ = os.WriteFile(filepath.Join(realHome, "inner.ini"), []byte("path="+inner+"\n"), 0o644)
	if _, err := SafeAVDDir("inner"); err != nil {
		t.Fatalf("an AVD inside a symlinked AVD home: %v", err)
	}
}
