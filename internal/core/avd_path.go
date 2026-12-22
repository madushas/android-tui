package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SafeAVDDir returns an AVD's directory, refusing anything that is neither inside AVDHome nor a genuine AVD
// directory for that name. The path in <avd>.ini is user-writable, so a stale, hand-edited or hostile value must
// never let a destructive action (delete, rename, clone, wipe) wander outside the AVD home. Symlinks are resolved
// on both sides (an AVD home can legitimately be a link), and the AVD directory itself must not be one.
func SafeAVDDir(name string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", fmt.Errorf("invalid AVD name %q", name)
	}
	d := AVDDir(name)
	if d == "" || d == "/" {
		return "", fmt.Errorf("refusing to touch %q", d)
	}
	if st, err := os.Lstat(d); err == nil && st.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("refusing to touch %s: the AVD directory is a symlink", d)
	}
	real := d
	if r, err := filepath.EvalSymlinks(d); err == nil {
		real = r // it does not exist yet: judge the lexical path instead
	}
	base := AVDHome
	if r, err := filepath.EvalSymlinks(AVDHome); err == nil {
		base = r
	}
	if rel, err := filepath.Rel(base, real); err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return d, nil
	}
	// A relocated AVD is still acceptable when it really is this AVD's directory.
	if IniGet(filepath.Join(d, "config.ini"), "AvdId") == name {
		return d, nil
	}
	return "", fmt.Errorf("refusing to touch %s: not an AVD directory", d)
}
