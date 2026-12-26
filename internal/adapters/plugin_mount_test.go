package adapters

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

var testHook = HookFiles(domain.PluginHook{
	Module: "sample_feed.fetch", Core: "core", Installer: "scripts/install_hermes.sh",
})

func pluginTree(t *testing.T) string {
	t.Helper()
	tree := filepath.Join(t.TempDir(), "fixture")
	writeText(t, tree+"/core/sample_feed/fetch.py", "# fake module\n")
	writeText(t, tree+"/scripts/install_hermes.sh", "exit 0\n")
	writeText(t, tree+"/plugin.yaml", "name: fixture\nversion: \"0.13.0\"  # fixture metadata\n")
	return tree
}

func pluginInfo(t *testing.T, tree string) domain.PluginInfo {
	t.Helper()
	info, err := ReadPluginInfo(tree, testHook)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestPluginDigestTracksPathsAndContents(t *testing.T) {
	tree := pluginTree(t)
	info := pluginInfo(t, tree)
	if info.Version != "0.13.0" || !strings.HasPrefix(info.Digest, "sha256:") || len(info.Digest) != 71 {
		t.Errorf("%+v", info)
	}
	seen := []domain.PluginInfo{info}
	check := func(step string) {
		got := pluginInfo(t, tree)
		if slices.Contains(seen, got) || got != pluginInfo(t, tree) {
			t.Errorf("%s: digest is not unique and stable", step)
		}
		seen = append(seen, got)
	}
	writeText(t, tree+"/extra.txt", "one")
	check("added")
	writeText(t, tree+"/extra.txt", "two")
	check("edited")
	if err := os.Rename(tree+"/extra.txt", tree+"/renamed.txt"); err != nil {
		t.Fatal(err)
	}
	check("renamed")
	if err := os.Symlink("core/sample_feed/fetch.py", tree+"/alias.py"); err != nil {
		t.Fatal(err)
	}
	check("linked inside")

	last := pluginInfo(t, tree)
	writeText(t, tree+"/core/__pycache__/ignored.txt", "x")
	writeText(t, tree+"/extra.pyc", "x")
	if pluginInfo(t, tree) != last {
		t.Error("bytecode changed the digest")
	}
}

func TestPluginMountRefusesUnsafeTreesWithoutNamingFiles(t *testing.T) {
	link := func(target string) func(*testing.T, string) {
		return func(t *testing.T, tree string) {
			if err := os.Symlink(target, tree+"/private-name"); err != nil {
				t.Fatal(err)
			}
		}
	}
	remove := func(path string) func(*testing.T, string) {
		return func(t *testing.T, tree string) {
			if err := os.Remove(filepath.Join(tree, path)); err != nil {
				t.Fatal(err)
			}
		}
	}
	manifest := func(text string) func(*testing.T, string) {
		return func(t *testing.T, tree string) { writeText(t, tree+"/plugin.yaml", text) }
	}
	outside := writeText(t, t.TempDir()+"/private-name", "private-name")
	for name, test := range map[string]struct {
		change  func(*testing.T, string)
		message string
	}{
		"link to an outside file":   {link(outside), "symlink"},
		"link to an outside folder": {link(filepath.Dir(outside)), "symlink"},
		"link cycle":                {link("."), "symlink"},
		"dangling link":             {link("nowhere"), "unreadable"},
		"no module":                 {remove("core/sample_feed/fetch.py"), "required"},
		"no installer":              {remove("scripts/install_hermes.sh"), "required"},
		"no manifest":               {remove("plugin.yaml"), "required"},
		"no version":                {manifest("metadata: private-name\n"), "version"},
		"two versions":              {manifest("version: 1\nversion: 2\n"), "version"},
		"missing folder":            {func(t *testing.T, tree string) { _ = os.RemoveAll(tree) }, "unreadable"},
	} {
		tree := pluginTree(t)
		test.change(t, tree)
		_, err := ReadPluginInfo(tree, testHook)
		if err == nil || !strings.Contains(err.Error(), test.message) || strings.Contains(err.Error(), "private-name") ||
			strings.Contains(err.Error(), tree) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
