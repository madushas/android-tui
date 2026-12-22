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
