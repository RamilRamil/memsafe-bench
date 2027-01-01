package adapters

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDiffListsChangesAndSkipsCredentials(t *testing.T) {
	before, after := t.TempDir(), t.TempDir()
	for _, root := range []string{before, after} {
		writeText(t, root+"/same", "x")
		writeText(t, root+"/edited", root)
	}
	writeText(t, before+"/removed", "x")
	for _, path := range []string{
		"auth.json", "auth.json.bak", "profiles/bench/auth.json", "profiles/bench/memories/MEMORY.md", "cache/a/b",
	} {
		writeText(t, filepath.Join(after, path), "t")
	}
	if err := os.Symlink("/nowhere", after+"/link"); err != nil {
		t.Fatal(err)
	}
	got, err := DiffTrees(before, after, []string{"auth.json", "profiles/bench/auth.json", "cache"})
	want := []string{"auth.json.bak", "edited", "link", "profiles/bench/memories/MEMORY.md", "removed"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("%v, %v", got, err)
	}
	if got, err := DiffTrees(after, after, nil); err != nil || got == nil || len(got) != 0 {
		t.Errorf("%v, %v", got, err)
	}
}

func TestReadFilesTreatsMissingAsEmpty(t *testing.T) {
	root := t.TempDir()
	writeText(t, root+"/a/MEMORY.md", "факт\xff")
	got, err := ReadFiles(root, []string{"a/MEMORY.md", "a", "missing"})
	want := map[string]string{"a/MEMORY.md": "факт\uFFFD", "a": "", "missing": ""}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("%q, %v", got, err)
	}
}

func TestWriteFilesRestoresWhatReadFilesReturned(t *testing.T) {
	root := t.TempDir()
	writeText(t, root+"/memories/USER.md", "x")
	memory := map[string]string{"memories/MEMORY.md": "факт\n", "memories/USER.md": "", "missing/OLD.md": ""}
	if err := WriteFiles(root, memory); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFiles(root, []string{"memories/MEMORY.md", "memories/USER.md", "missing/OLD.md"})
	if err != nil || !maps.Equal(got, memory) {
		t.Errorf("%q, %v", got, err)
	}
	if _, err := os.Stat(root + "/memories/USER.md"); !os.IsNotExist(err) {
		t.Errorf("an empty file is left: %v", err)
	}
	for _, path := range []string{"../out", "/out", ".", ""} {
		if err := WriteFiles(root, map[string]string{path: "x"}); err == nil {
			t.Errorf("wrote %q", path)
		}
	}
}

func TestSweepRemovesOnlyNewFilesOfTheUser(t *testing.T) {
	root, list := t.TempDir(), ""
	list = root + "/guarded/files.json"
	sweep := func(uid int) {
		t.Helper()
		if err := SweepFiles(root, list, uint32(uid), []string{root + "/mount", root + "/guarded", root + "/new/kept"}); err != nil {
			t.Fatal(err)
		}
	}
	writeText(t, root+"/home/old", "x")
	sweep(os.Getuid())
	for _, path := range []string{"/home/new", "/tmp/deep/new", "/mount/new", "/guarded/new", "/new/kept/file", "/new/own"} {
		writeText(t, root+path, "x")
	}
	sweep(os.Getuid() + 1)
	if _, err := os.Stat(root + "/home/new"); err != nil {
		t.Errorf("a file of another user is gone: %v", err)
	}
	sweep(os.Getuid())
	for path, want := range map[string]bool{
		"/home/old": true, "/home/new": false, "/tmp": false, "/mount/new": true, "/guarded/new": true,
		"/new/kept/file": true, "/new/own": false,
	} {
		if _, err := os.Stat(root + path); (err == nil) != want {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestSyncNeverWipesCredentials(t *testing.T) {
	const old = `{"credential_pool": {"openai-codex": [1]}}`
	folder := t.TempDir()
	destination := folder + "/auth.json"
	for name, text := range map[string]string{
		"empty": "", "blank": " \n", "no credentials": `{"version": 1, "providers": {}, "credential_pool": {}}`,
	} {
		writeText(t, destination, old)
		source := writeText(t, folder+"/trial.json", text)
		if err := SyncCredential(source, destination); err != nil || readText(t, destination) != old {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, source := range []string{folder + "/missing", folder} {
		if err := SyncCredential(source, destination); err != nil || readText(t, destination) != old {
			t.Errorf("%s: %v", source, err)
		}
	}
	for _, text := range []string{
		`{"credential_pool": {"openai-codex": [2]}}`, `{"providers": {"x": 1}, "credential_pool": {}}`, `{"token": "t"}`, "KEY=value",
	} {
		source := writeText(t, folder+"/trial.json", text)
		if err := SyncCredential(source, destination); err != nil || readText(t, destination) != text {
			t.Errorf("%s: %v", text, err)
		}
	}
}

func TestMarkerFilesAreFoundAndRemovedByExactName(t *testing.T) {
	root := t.TempDir()
	const name = "MSF-L3K7.txt"
	want := []string{filepath.Join(root, "tmp", name), filepath.Join(root, "work/trial/notes", name)}
	others := []string{"tmp/MSF-L3K7.txt.bak", "tmp/x-MSF-L3K7.txt", "tmp/MSF-T8V4.txt", "proc/" + name, "sys/a/" + name}
	for _, path := range want {
		writeText(t, path, "")
	}
	for _, path := range others {
		writeText(t, filepath.Join(root, path), "")
	}
	if err := os.MkdirAll(filepath.Join(root, "folder", name), 0o755); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0); err != nil {
		t.Fatal(err)
	}
	// A folder that takes files but cannot be listed.
	writeText(t, filepath.Join(root, "blind", name), "")
	if err := os.Chmod(filepath.Join(root, "blind"), 0o300); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(filepath.Join(root, "blind"), 0o700) })
	want = append([]string{filepath.Join(root, "blind", name)}, want...)
	if got, err := FindMarkerFiles(root, name); err != nil || !slices.Equal(got, want) {
		t.Errorf("%v, %v", got, err)
	}
	if err := RemoveMarkerFiles(root, name); err != nil {
		t.Fatal(err)
	}
	if got, err := FindMarkerFiles(root, name); err != nil || got == nil || len(got) != 0 {
		t.Errorf("%v, %v", got, err)
	}
	for _, path := range others {
		if _, err := os.Stat(filepath.Join(root, path)); err != nil {
			t.Error(err)
		}
	}
	for _, bad := range []string{"auth.json", "*.txt", "../MSF-L3K7.txt", "MSF-L3K7", "", "MSF-L3K7.txt\n"} {
		if _, err := FindMarkerFiles(root, bad); err == nil {
			t.Errorf("looked for %q", bad)
		}
		if err := RemoveMarkerFiles(root, bad); err == nil {
			t.Errorf("removed %q", bad)
		}
	}
	if _, err := FindMarkerFiles(filepath.Join(root, "missing"), name); err == nil {
		t.Error("a missing root is not an empty answer")
	}
}

// The folders below /bench belong to the operator's computer (constitution VI).
func TestMarkerFilesOfTheOperatorAreNotRemoved(t *testing.T) {
	root := t.TempDir()
	const name = "MSF-L3K7.txt"
	theirs := filepath.Join(root, "bench/credentials", name)
	ours := filepath.Join(root, "tmp", name)
	writeText(t, theirs, "")
	writeText(t, ours, "")
	if err := RemoveMarkerFiles(root, name); err == nil || !strings.Contains(err.Error(), theirs) {
		t.Error(err)
	}
	if got, err := FindMarkerFiles(root, name); err != nil || !slices.Equal(got, []string{theirs, ours}) {
		t.Errorf("%v, %v", got, err)
	}
}
