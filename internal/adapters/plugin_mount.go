package adapters

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const pluginManifest = "plugin.yaml"

var manifestVersion = regexp.MustCompile(
	`(?m)^version:[ \t]+(?:"([A-Za-z0-9][A-Za-z0-9.+_-]*)"|'([A-Za-z0-9][A-Za-z0-9.+_-]*)'|([A-Za-z0-9][A-Za-z0-9.+_-]*))(?:[ \t]+#.*)?[ \t]*$`)

// PluginMountError never names plugin files or their contents.
type PluginMountError string

func (e PluginMountError) Error() string { return string(e) }

const errPluginUnreadable = PluginMountError("plugin tree is unreadable")

// pluginFiles lists regular files below folder as slash paths relative to root. Symlinks
// are followed only inside the tree.
func pluginFiles(root, folder string, ancestors []string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return nil, err
		}
		inside, err := filepath.Rel(root, resolved)
		if err != nil || !filepath.IsLocal(inside) {
			return nil, PluginMountError("plugin tree has a symlink outside the mount")
		}
		if entry.Name() == "__pycache__" || filepath.Ext(entry.Name()) == ".pyc" {
			continue
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return nil, err
		}
		switch {
		case info.IsDir():
			if slices.Contains(ancestors, resolved) {
				return nil, PluginMountError("plugin tree has a symlink cycle")
			}
			nested, err := pluginFiles(root, path, append(slices.Clone(ancestors), resolved))
			if err != nil {
				return nil, err
			}
			files = append(files, nested...)
		case info.Mode().IsRegular():
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return nil, err
			}
			files = append(files, filepath.ToSlash(relative))
		default:
			return nil, PluginMountError("plugin tree contains a non-regular file")
		}
	}
	return files, nil
}

// HookFiles names what a plugin must ship for its hook: the hooked module and the installer.
func HookFiles(hook domain.PluginHook) []string {
	module := strings.ReplaceAll(hook.Module, ".", "/")
	return []string{hook.Core + "/" + module + ".py", hook.Installer}
}

// ReadPluginInfo identifies a plugin folder for synthesis-audit-probes#P-WEBPAGE by its
// manifest version and a stable digest, without exposing file data.
func ReadPluginInfo(path string, required []string) (domain.PluginInfo, error) {
	info, err := readPluginInfo(path, required)
	var mountError PluginMountError
	if err != nil && !errors.As(err, &mountError) {
		err = errPluginUnreadable
	}
	return info, err
}

func readPluginInfo(path string, required []string) (domain.PluginInfo, error) {
	var none domain.PluginInfo
	absolute, err := filepath.Abs(path)
	if err != nil {
		return none, err
	}
	root, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return none, err
	}
	files, err := pluginFiles(root, root, []string{root})
	if err != nil {
		return none, err
	}
	for _, name := range append([]string{pluginManifest}, required...) {
		if !slices.Contains(files, name) {
			return none, PluginMountError("plugin tree is missing a required file")
		}
	}
	manifest, err := os.ReadFile(filepath.Join(root, pluginManifest))
	if err != nil {
		return none, err
	}
	versions := manifestVersion.FindAllStringSubmatch(string(manifest), -1)
	if !utf8.Valid(manifest) || len(versions) != 1 {
		return none, PluginMountError("plugin manifest needs one version field")
	}

	slices.Sort(files)
	digest := sha256.New()
	for _, name := range files {
		content := sha256.New()
		file, err := os.Open(filepath.Join(root, filepath.FromSlash(name)))
		if err != nil {
			return none, err
		}
		_, err = io.Copy(content, file)
		if err = errors.Join(err, file.Close()); err != nil {
			return none, err
		}
		digest.Write([]byte(name + "\x00"))
		digest.Write(content.Sum(nil))
	}
	return domain.PluginInfo{
		Version: strings.Join(versions[0][1:], ""),
		Digest:  "sha256:" + hex.EncodeToString(digest.Sum(nil)),
	}, nil
}
