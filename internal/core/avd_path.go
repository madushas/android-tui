package core

import (
	"fmt"
	"path/filepath"
	"strings"
)

// SafeAVDDir returns an AVD's directory, refusing anything that is neither inside AVDHome nor a genuine AVD
// directory for that name. The path in <avd>.ini is user-writable, so a stale, hand-edited or hostile value must
// never let a destructive action (delete, rename, clone, wipe) wander outside the AVD home.
func SafeAVDDir(name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", fmt.Errorf("invalid AVD name %q", name)
	}
	d := AVDDir(name)
	if d == "" || d == "/" {
		return "", fmt.Errorf("refusing to touch %q", d)
	}
	if rel, err := filepath.Rel(AVDHome, d); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return d, nil
	}
	// A relocated AVD is still acceptable when it really is this AVD's directory.
	if IniGet(filepath.Join(d, "config.ini"), "AvdId") == name {
		return d, nil
	}
	return "", fmt.Errorf("refusing to touch %s: not an AVD directory", d)
}
