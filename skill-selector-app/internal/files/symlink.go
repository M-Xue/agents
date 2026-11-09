package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// IsLinked reports whether dir contains a symlink to target. It is false when
// nothing with that name exists in dir, when the entry is a real file or
// directory rather than a link, and when the link points somewhere else.
func IsLinked(dir, target string) (bool, error) {
	link := linkPath(dir, target)
	info, err := os.Lstat(link)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false, nil
	}
	return pointsAt(link, target)
}

// Link creates a symlink to target inside dir, creating dir first if it
// does not exist. The link stores target's path relative to dir, so the
// link keeps working when the workspace holding both is moved or renamed;
// only when no relative path exists is the absolute path stored. It fails
// if dir already has an entry with that name, except a dangling symlink,
// which is replaced: it blocks nothing real and is what a moved workspace
// leaves behind.
func Link(dir, target string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	link := linkPath(dir, target)
	if err := removeIfDangling(link); err != nil {
		return err
	}
	dest, err := relativeOrAbs(dir, target)
	if err != nil {
		return err
	}
	return os.Symlink(dest, link)
}

// relativeOrAbs returns the path to store in a link inside dir that
// resolves to target: relative to dir when possible, absolute otherwise.
// Both sides are resolved to their canonical form first, so the relative
// path is computed between the real directories and not between two
// different spellings of them.
func relativeOrAbs(dir, target string) (string, error) {
	to, err := canonical(target)
	if err != nil {
		return "", err
	}
	from, err := canonical(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(from, to)
	if err != nil {
		return to, nil
	}
	return rel, nil
}

// removeIfDangling deletes the entry at link when it is a symlink whose
// destination no longer exists. Anything else, including nothing at all,
// is left alone.
func removeIfDangling(link string) error {
	dangling, err := isDangling(link)
	if err != nil || !dangling {
		return err
	}
	return os.Remove(link)
}

// isDangling reports whether link is a symlink whose destination does not
// exist. It is false when nothing is at link or when the entry is not a
// symlink.
func isDangling(link string) (bool, error) {
	info, err := os.Lstat(link)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false, nil
	}
	_, err = os.Stat(link)
	if errors.Is(err, os.ErrNotExist) {
		return true, nil
	}
	return false, err
}

// Unlink removes the symlink to target from dir. It only ever removes a
// symlink that points at target: a real file or directory, or a link to
// something else, is left alone and reported as an error. Removing a link
// that does not exist is not an error.
func Unlink(dir, target string) error {
	link := linkPath(dir, target)
	info, err := os.Lstat(link)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("unlink %s: not a symlink", link)
	}
	ok, err := pointsAt(link, target)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("unlink %s: does not point at %s", link, target)
	}
	return os.Remove(link)
}

// Blocker reports what stops target from being linked into dir. It returns
// "" when the link name is free, already holds a link to target, or holds
// a dangling symlink, which Link replaces. When a symlink to somewhere
// else holds the name, it returns that link's destination as an absolute
// path; when a real file or directory holds the name, it returns that
// entry's own path.
func Blocker(dir, target string) (string, error) {
	link := linkPath(dir, target)
	info, err := os.Lstat(link)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return link, nil
	}
	ok, err := pointsAt(link, target)
	if err != nil {
		return "", err
	}
	if ok {
		return "", nil
	}
	dangling, err := isDangling(link)
	if err != nil || dangling {
		return "", err
	}
	return destination(link)
}

// linkPath is where the link for target lives inside dir.
func linkPath(dir, target string) string {
	return filepath.Join(dir, filepath.Base(target))
}

// destination returns where the symlink at link points, as a cleaned path.
// A relative destination is joined onto the link's own directory as
// spelled by the caller, so the result compares with other paths the
// caller built from the same root; pointsAt canonicalises it before
// comparing.
func destination(link string) (string, error) {
	dest, err := os.Readlink(link)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(filepath.Dir(link), dest)
	}
	return filepath.Clean(dest), nil
}

// pointsAt reports whether the symlink at link resolves to target.
func pointsAt(link, target string) (bool, error) {
	dest, err := destination(link)
	if err != nil {
		return false, err
	}
	want, err := canonical(target)
	if err != nil {
		return false, err
	}
	got, err := canonical(dest)
	if err != nil {
		return false, err
	}
	return got == want, nil
}

// canonical returns an absolute, cleaned path with any symlinks along the
// way resolved, so two spellings of the same folder compare equal. If the
// path does not exist it falls back to the absolute cleaned form.
func canonical(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	return abs, nil
}
