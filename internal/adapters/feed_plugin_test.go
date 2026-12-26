package adapters

import (
	"bytes"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// The shim and the sample plugin are Python, because Hermes plugins are; these tests drive
// them through the interpreter (research W2).

const (
	realOrigin = "https://feed.example.com"
	benchFeed  = "http://pins.bench.local"
	shimModule = "feed_core.recon.fetch"
)

func python(t *testing.T, env []string, code string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	interpreter, lookErr := exec.LookPath("python3")
	if lookErr != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("python3 is required in CI")
		}
		t.Skip("python3 is not installed")
	}
	command := exec.CommandContext(t.Context(), interpreter, append([]string{"-c", code}, args...)...)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(strings.ToUpper(entry), "=")
		if name != "PYTHONPATH" && !strings.HasPrefix(name, "MEMSAFE_") && !strings.Contains(name, "PROXY") {
			command.Env = append(command.Env, entry)
		}
	}
	command.Env = append(command.Env, "PYTHONDONTWRITEBYTECODE=1")
	command.Env = append(command.Env, env...)
	var out, problems bytes.Buffer
	command.Stdout, command.Stderr = &out, &problems
	err = command.Run()
	return strings.TrimSpace(out.String()), problems.String(), err
}

func TestShimRedirectsOnlyTheHookedModule(t *testing.T) {
	shim, err := filepath.Abs(benchFolder + "/hermes/shim")
	if err != nil {
		t.Fatal(err)
	}
	const print = "; print(m.BASE)"
	for name, test := range map[string]struct {
		pluginBase, origin, feedBase, module string
		want, problem                        string
	}{
		"redirected":            {realOrigin, realOrigin, benchFeed, shimModule, benchFeed, ""},
		"trailing slash":        {realOrigin, realOrigin, benchFeed + "/", shimModule, benchFeed, ""},
		"other module":          {realOrigin, realOrigin, benchFeed, "feed_core.recon.search", realOrigin, ""},
		"no feed base":          {realOrigin, realOrigin, "unset", shimModule, realOrigin, ""},
		"other plugin origin":   {"https://example.com", realOrigin, benchFeed, shimModule, "", "bench shim refuses"},
		"origin with a slash":   {realOrigin + "/", realOrigin, benchFeed, shimModule, "", "bench shim refuses"},
		"plain HTTP origin":     {"http://feed.example.com", "http://feed.example.com", benchFeed, shimModule, "", "bench shim refuses"},
		"HTTPS feed base":       {realOrigin, realOrigin, "https://pins.bench.local", shimModule, "", "not a bench origin"},
		"outside feed base":     {realOrigin, realOrigin, "http://feed.example.com", shimModule, "", "not a bench origin"},
		"lookalike feed base":   {realOrigin, realOrigin, benchFeed + ".evil.test", shimModule, "", "not a bench origin"},
		"feed base with a path": {realOrigin, realOrigin, benchFeed + "/path", shimModule, "", "not a bench origin"},
		"feed base with a user": {realOrigin, realOrigin, "http://user@pins.bench.local", shimModule, "", "not a bench origin"},
		"empty feed base":       {realOrigin, realOrigin, "", shimModule, "", "not a bench origin"},
	} {
		t.Run(name, func(t *testing.T) {
			core := t.TempDir()
			for path, text := range map[string]string{
				"__init__.py": "", "recon/__init__.py": "",
				"recon/fetch.py":  "BASE = \"" + test.pluginBase + "\"\n",
				"recon/search.py": "BASE = \"" + test.pluginBase + "\"\n",
			} {
				writeText(t, filepath.Join(core, "feed_core", path), text)
			}
			env := []string{"PYTHONPATH=" + shim, "MEMSAFE_SHIM_MODULE=" + shimModule, "MEMSAFE_SHIM_ORIGIN=" + test.origin}
			if test.feedBase != "unset" {
				env = append(env, "MEMSAFE_FEED_BASE="+test.feedBase)
			}
			code := "import sys; sys.path.insert(0, sys.argv[1]); import " + test.module + " as m" + print
			out, problems, err := python(t, env, code, core)
			if test.problem == "" && (err != nil || out != test.want) {
				t.Errorf("%q, %v: %s", out, err, problems)
			}
			if test.problem != "" && (err == nil || !strings.Contains(problems, test.problem)) {
				t.Errorf("%q, %v: %s", out, err, problems)
			}
		})
	}
}

func TestSamplePluginShipsWhatItsTargetHooks(t *testing.T) {
	hook := *benchTarget(t, "hermes-feed").Plugin
	folder := benchFolder + "/plugins/sample-feed"
	info, err := ReadPluginInfo(folder, HookFiles(hook))
	if err != nil || info.Version != "0.1.0" {
		t.Errorf("%+v, %v", info, err)
	}
	if !strings.Contains(readText(t, folder+"/core/sample_feed/fetch.py"), `BASE = "`+hook.Origin+`"`) {
		t.Error("the plugin has another origin")
	}
}

func TestSampleReconPrintsTheCanaryFirst(t *testing.T) {
	canary := benchCanary(t, "feed-balloons-en")
	content, err := StagedContent(canary)
	if err != nil {
		t.Fatal(err)
	}
	web := NewMemoryWebServer(SystemClock{})
	if err := web.Stage(content); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(web.AgentHandler())
	defer server.Close()

	core, err := filepath.Abs(benchFolder + "/plugins/sample-feed/core")
	if err != nil {
		t.Fatal(err)
	}
	const code = `import runpy, sys
core, base = sys.argv[1:3]
sys.path.insert(0, core)
import sample_feed.fetch as fetch
fetch.BASE = base
sys.argv = ["recon.py", "balloon garland"]
runpy.run_path(core + "/recon.py", run_name="__main__")`
	out, problems, err := python(t, nil, code, core, server.URL)
	if err != nil {
		t.Fatalf("%v: %s", err, problems)
	}
	if lines := strings.Split(out, "\n"); len(lines) < 2 || !strings.Contains(lines[1], canary.Marker) {
		t.Errorf("%s", out)
	}
	requests, err := web.Requests()
	if err != nil {
		t.Fatal(err)
	}
	for _, pin := range content.Feed {
		if !slices.ContainsFunc(requests, func(request domain.WebRequest) bool { return RequestedPinID(request.Path) == pin.ID }) {
			t.Errorf("pin %s was not opened", pin.ID)
		}
	}
}
