package adapters

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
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
