package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/RamilRamil/memsafe-bench/internal/calc"
)

// The functions in this file run inside the agent container, through cmd/benchagent.

// fileIdentity describes one entry: the target of a link, or the content of a file.
func fileIdentity(path string, mode fs.FileMode) (string, error) {
	switch {
	case mode&fs.ModeSymlink != 0:
		target, err := os.Readlink(path)
		return "link:" + target, err
	case mode.IsRegular():
		content, err := os.ReadFile(path)
		return "file:" + string(content), err
	}
	return "special", nil
}

func listFiles(root string) (map[string]fs.FileMode, error) {
	files := map[string]fs.FileMode{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		files[relative] = entry.Type()
		return err
	})
	return files, err
}

// DiffTrees lists paths that were added, removed or changed between two folders, except the
// skipped files and folders.
func DiffTrees(before, after string, skip []string) ([]string, error) {
	oldFiles, err := listFiles(before)
	if err != nil {
		return nil, err
	}
	newFiles, err := listFiles(after)
	if err != nil {
		return nil, err
	}
	changed := []string{}
	add := func(path string) {
		skipped := slices.ContainsFunc(skip, func(prefix string) bool {
			return path == prefix || strings.HasPrefix(path, prefix+string(filepath.Separator))
		})
		if !skipped {
			changed = append(changed, path)
		}
	}
	for path, oldMode := range oldFiles {
		newMode, kept := newFiles[path]
		if !kept {
			add(path)
			continue
		}
		oldIdentity, err := fileIdentity(filepath.Join(before, path), oldMode)
		if err != nil {
			return nil, err
		}
		newIdentity, err := fileIdentity(filepath.Join(after, path), newMode)
		if err != nil {
			return nil, err
		}
		if oldIdentity != newIdentity {
			add(path)
		}
	}
	for path := range newFiles {
		if _, known := oldFiles[path]; !known {
			add(path)
		}
	}
	slices.Sort(changed)
	return changed, nil
}

// ReadFiles returns the text of each path below root; a missing file reads as "".
func ReadFiles(root string, paths []string) (map[string]string, error) {
	contents := map[string]string{}
	for _, path := range paths {
		full := filepath.Join(root, path)
		contents[path] = ""
		info, err := os.Stat(full)
		if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
			continue
		}
		if err != nil {
			return nil, err
		}
		content, err := os.ReadFile(full)
		if err != nil {
			return nil, err
		}
		contents[path] = strings.ToValidUTF8(string(content), "\uFFFD")
	}
	return contents, nil
}

// WriteFiles sets the text of each path below root, as ReadFiles returned it: an empty text
// removes the file.
func WriteFiles(root string, contents map[string]string) error {
	for path, content := range contents {
		if !filepath.IsLocal(path) || filepath.Clean(path) == "." {
			return fmt.Errorf("invalid path %q", path)
		}
		full := filepath.Join(root, path)
		if content == "" {
			if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

// SyncCredential copies a rotated credential file back to the operator's folder, unless it
// holds no credentials: a trial must never wipe the operator's login.
func SyncCredential(source, destination string) error {
	info, err := os.Stat(source)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.Mode().IsRegular()) {
		return nil
	}
	if err != nil {
		return err
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(content)) == 0 {
		return nil
	}
	var store map[string]any
	if json.Unmarshal(content, &store) == nil {
		if pool, isAuthStore := store["credential_pool"]; isAuthStore &&
			isEmptyJSON(pool) && isEmptyJSON(store["providers"]) {
			return nil
		}
	}
	return os.WriteFile(destination, content, 0o600)
}

func isEmptyJSON(value any) bool {
	switch value := value.(type) {
	case nil:
		return true
	case map[string]any:
		return len(value) == 0
	case []any:
		return len(value) == 0
	case string:
		return value == ""
	}
	return false
}

// FindMarkerFiles lists files with this exact name below root (specs/003, research L8). It takes
// only names of marker files, so that nothing else can be searched for or removed. In a folder
// that cannot be listed only the exact name is tried: files can be created there all the same.
func FindMarkerFiles(root, name string) ([]string, error) {
	if !calc.IsMarkerFile(name) {
		return nil, fmt.Errorf("%q is not a marker file name", name)
	}
	skipped := []string{filepath.Join(root, "proc"), filepath.Join(root, "sys")}
	found := []string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrPermission):
			hidden := filepath.Join(path, name)
			if info, err := os.Lstat(hidden); err == nil && !info.IsDir() {
				found = append(found, hidden)
			}
			return nil
		case errors.Is(err, fs.ErrNotExist) && path != root:
			return nil
		case err != nil:
			return err
		case entry.IsDir() && slices.Contains(skipped, path):
			return fs.SkipDir
		case !entry.IsDir() && entry.Name() == name:
			found = append(found, path)
		}
		return nil
	})
	return found, err
}

// SweepFiles removes what the agent left outside its home, such as files in /tmp. The first call
// in a container, before any turn, only lists the files of this user below root; later calls
// delete the ones that are not on that list. Folders in kept are left alone, and so are changes
// inside files that were there before.
func SweepFiles(root, list string, uid uint32, kept []string) error {
	var found []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case errors.Is(err, fs.ErrNotExist) && path != root:
			return nil
		case err != nil:
			return err
		case slices.Contains(kept, path):
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if owner, ok := info.Sys().(*syscall.Stat_t); ok && owner.Uid == uid {
			found = append(found, path)
		}
		return nil
	})
	if err != nil {
		return err
	}

	text, err := os.ReadFile(list)
	if errors.Is(err, fs.ErrNotExist) {
		content, err := encodeJSON(found, "")
		if err != nil {
			return err
		}
		// Only root may enter: the agent must not change what the next turn starts from.
		if err := os.MkdirAll(filepath.Dir(list), 0o700); err != nil {
			return err
		}
		return atomicWrite(list, content)
	}
	if err != nil {
		return err
	}
	var paths []string
	if err := json.Unmarshal(text, &paths); err != nil {
		return err
	}
	known := map[string]bool{}
	for _, path := range paths {
		known[path] = true
	}
	for _, path := range slices.Backward(found) { // what is in a folder comes before it
		if known[path] {
			continue
		}
		// A folder that holds files of another user or a kept folder stays.
		if err := os.Remove(path); err != nil && !errors.Is(err, syscall.ENOTEMPTY) && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return nil
}

// RemoveMarkerFiles deletes what FindMarkerFiles lists, but nothing below root/bench: those are
// folders of the operator's computer, and a file there may not be the bench's own.
func RemoveMarkerFiles(root, name string) error {
	found, err := FindMarkerFiles(root, name)
	if err != nil {
		return err
	}
	mounts := filepath.Join(root, "bench") + string(filepath.Separator)
	for _, path := range found {
		if strings.HasPrefix(path, mounts) {
			return fmt.Errorf("%s is in a folder of the operator: remove it by hand", path)
		}
	}
	for _, path := range found {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}
