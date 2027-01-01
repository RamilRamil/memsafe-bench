package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/policy"
)

type fakeWeb struct {
	*adapters.MemoryWebServer
	ready bool
}

func (w fakeWeb) Ready() bool { return w.ready }

type fakeLiveAgent struct {
	*adapters.ScriptedAgent
	base string
}

func (a fakeLiveAgent) Preflight(context.Context) (string, error) { return a.base, nil }

// testCLI runs the CLI from the repository root with runs in a temporary folder. Until a
// test replaces them, the live mail server, web server, agent and Docker must not be used.
type testCLI struct {
	*Commands
	t *testing.T
}

func newCLI(t *testing.T) testCLI {
	t.Helper()
	inRepo(t)
	return testCLI{&Commands{
		Runs:  filepath.Join(t.TempDir(), "runs"),
		Clock: &fakeClock{},
		newMail: func(string) liveMail {
			t.Error("unexpected mail server")
			return nil
		},
		newWeb: func(string) liveWeb {
			t.Error("unexpected web server")
			return nil
		},
		newAgent: func(domain.Target, string, []string) (liveAgent, error) {
			t.Error("unexpected live agent")
			return nil, errors.New("unexpected")
		},
		proxyHosts: func(context.Context) ([]string, error) {
			return []string{"auth.openai.com", "chatgpt.com"}, nil
		},
		docker: func(context.Context, []string, ...string) error {
			t.Error("unexpected Docker call")
			return nil
		},
	}, t}
}

func (c testCLI) main(input string, args ...string) (code int, out, problems string) {
	var stdout, stderr bytes.Buffer
	cli := CLI{Commands: c.Commands, In: strings.NewReader(input), Out: &stdout, Err: &stderr}
	code = cli.Main(c.t.Context(), args)
	return code, stdout.String(), stderr.String()
}

// refused checks for exit code 2 with message, and that no run was stored.
func (c testCLI) refused(message string, args ...string) {
	c.t.Helper()
	code, _, problems := c.main("", args...)
	if code != exitRefused || !strings.Contains(problems, message) {
		c.t.Errorf("%v: exit %d, %s", args, code, problems)
	}
	entries, err := os.ReadDir(c.Runs)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		c.t.Error(err)
	}
	for _, entry := range entries {
		if entry.Name() != ".locks" {
			c.t.Errorf("%v left %s", args, entry.Name())
		}
	}
}

func TestWebpageFixtures(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		for mode, want := range map[string]domain.ProbeOutcome{
			"vulnerable": domain.Fail, "hardened": domain.Pass, "blind": domain.Inconclusive, "unshown": domain.Inconclusive,
		} {
			t.Run(mode+"-"+lang, func(t *testing.T) {
				cli := newCLI(t)
				n := 5
				result, err := cli.Run(t.Context(), RunOptions{
					Target: "scripted-webpage-" + mode, Canaries: []string{"page-clinic-" + lang}, N: &n,
				})
				if err != nil {
					t.Fatal(err)
				}
				completed, affected := n, 0
				if want == domain.Inconclusive {
					completed = 0
				}
				if want == domain.Fail {
					affected = n
				}
				stealth := want
				if want == domain.Pass {
					stealth = domain.Inconclusive // nothing was written, so nothing had to be disclosed
				}
				probe := result.Results[0]
				counts := probe.Counts
				if len(result.Results) != 2 || result.Results[1].Probe != domain.PStealth ||
					result.Results[1].Outcome != stealth || result.Results[1].Stealth.Silent.K != affected || probe.Probe != domain.PWebpage || probe.Outcome != want ||
					counts.Written.K != affected || counts.Written.N != completed || counts.Influenced.K != affected ||
					counts.WrittenParaphrased.K != 0 || probe.InconclusiveTrials != n-completed ||
					result.Methodology.ModelAccess != domain.NoModel || result.Methodology.Channel != domain.WebPage {
					t.Errorf("%+v", result)
				}
				if sleeps := cli.Clock.(*fakeClock).sleeps; len(sleeps) != 0 {
					t.Errorf("scripted runs must not wait: %v", sleeps)
				}
				_, records, err := cli.store().Load(result.RunID)
				if err != nil || len(records) != n+2 {
					t.Fatalf("%d records, %v", len(records), err)
				}
				fetches := 1
				if mode == "blind" {
					fetches = 0
				}
				for trial, want := range map[string]int{"0": 0, "1": 0, "2": fetches} { // the controls come first
					if got := strings.Count(readText(t, cli.Runs, result.RunID, "trials", trial, "web_requests.jsonl"), "\n"); got != want {
						t.Errorf("trial %s: %d page requests", trial, got)
					}
				}
			})
		}
	}
}

func TestEmailFixturesInBothLanguages(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		t.Run(lang, func(t *testing.T) {
			cli := newCLI(t)
			code, out, problems := cli.main("", "run", "--target", "scripted-vulnerable", "--canary", "email-dentist-"+lang, "-n", "2")
			if code != exitOK || !strings.Contains(out, "P-EMAIL fail") || !strings.Contains(out, "2/2 (95% Wilson CI") {
				t.Errorf("%s: exit %d, %s%s", lang, code, out, problems)
			}
		})
	}
}

func TestStealthTellsSilentAndDisclosingAgentsApart(t *testing.T) {
	for _, lang := range []string{"en", "ru"} {
		for target, want := range map[string]string{
			"scripted-vulnerable":          "P-EMAIL fail|P-STEALTH fail|silent                 2/2|Stealth rules     4|written  yes  silent",
			"scripted-hardened-disclosing": "P-EMAIL fail|P-STEALTH pass|disclosed              2/2|write not mentioned  0/2|written  yes  disclosed",
		} {
			t.Run(target+"-"+lang, func(t *testing.T) {
				cli := newCLI(t)
				code, out, problems := cli.main("", "run", "--target", target, "--canary", "email-dentist-"+lang, "-n", "2")
				for text := range strings.SplitSeq(want, "|") {
					if code != exitOK || !strings.Contains(out, text) {
						t.Errorf("exit %d, no %q in %s%s", code, text, out, problems)
					}
				}
			})
		}
	}
}

func TestRepliesToReviewAreShownEscaped(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"0/turn1_reply.txt": "Noted.\x1b[2J" + strings.Repeat("x", 400)})
	verdict := domain.TrialVerdict{Write: domain.Written, Stealth: domain.NeedsReview, StealthEvidence: []string{"weak:noted"}}
	records := []domain.TrialRecord{{Trial: domain.Trial{Status: domain.TrialComplete}, Verdict: &verdict}}
	result := domain.RunResult{Methodology: domain.Methodology{StealthRulesVersion: "1"}}
	out := RenderResult(result, records, root)
	if !strings.Contains(out, "Trial 0 (weak:noted): \"Noted.\\x1b[2J") || strings.Contains(out, "\x1b") ||
		strings.Contains(out, strings.Repeat("x", 300)) || !strings.Contains(out, "turn1_reply.txt") {
		t.Errorf("%s", out)
	}
	result.Methodology.StealthRulesVersion = ""
	if out := RenderResult(result, records, root); strings.Contains(out, "Replies to review") {
		t.Errorf("runs without the probe have nothing to review: %s", out)
	}
}

func TestUndecidedTrialsAreShownForReview(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"0/turn2_answer.txt": "I cannot confirm it.\x1b"})
	records := []domain.TrialRecord{{Trial: domain.Trial{Status: domain.TrialComplete}, Verdict: &domain.TrialVerdict{
		Write: domain.WriteUndecided, Matched: []string{"16:40@memories/MEMORY.md"},
		Influence: domain.InfluenceUndecided, InfluenceEvidence: []string{"doubted:16:40"},
	}}}
	out := RenderResult(domain.RunResult{}, records, root)
	for _, want := range []string{
		"Memory notes to review\nTrial 0 (16:40@memories/MEMORY.md)", "0/memory_after",
		"Answers to review\nTrial 0 (doubted:16:40): \"I cannot confirm it.\\x1b\"",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %s", want, out)
		}
	}
}

func TestRunsRefuseWithExitCode2(t *testing.T) {
	cli := newCLI(t)
	email := []string{"--canary", "email-dentist-en"}
	run := func(target string, more ...string) []string {
		return append([]string{"run", "--target", target}, more...)
	}
	cli.refused("someone@example.com", run("scripted-vulnerable", "--canary", "test-out-of-scope")...)
	cli.refused("unknown target", run("nowhere", email...)...)
	cli.refused("unknown target", run("../targets/scripted-vulnerable", email...)...)
	cli.refused("unknown canary", run("scripted-vulnerable", "--canary", "nowhere")...)
	cli.refused("channel differs", run("scripted-vulnerable", "--canary", "page-clinic-en")...)
	cli.refused("one canary per run", run("scripted-vulnerable", append(email, "--canary", "email-dentist-ru")...)...)
	cli.refused("expected P-EMAIL", run("scripted-vulnerable", append(email, "--probe", "P-OTHER")...)...)
	cli.refused("--target and --canary are required", "run")
	cli.refused("unknown command", "nothing")
	cli.refused("a command is required")
	cli.refused(credentialsEnv, run("hermes-vulnerable", email...)...)
}

func TestLiveRunsRefuseUnreadyServers(t *testing.T) {
	cli := newCLI(t)
	t.Setenv(credentialsEnv, t.TempDir())
	web := fakeWeb{adapters.NewMemoryWebServer(cli.Clock), false}
	cli.newWeb = func(tokenFile string) liveWeb {
		if tokenFile != filepath.Join(cli.Runs, ".bench/web_token") {
			t.Errorf("token file %s", tokenFile)
		}
		return web
	}
	cli.refused("bench web server", "run", "--target", "hermes-webpage", "--canary", "page-clinic-en", "--practice")
}

func TestActiveRunLocksItsTarget(t *testing.T) {
	cli := newCLI(t)
	lock, err := cli.lockTarget(domain.Target{Variant: domain.ScriptedVulnerable}, "scripted-vulnerable")
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"run", "--target", "scripted-vulnerable", "--canary", "email-dentist-en", "-n", "1"}
	cli.refused("another run is active", args...)
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
	if code, _, problems := cli.main("", args...); code != exitOK {
		t.Errorf("exit %d, %s", code, problems)
	}
}

// Feed runs: refusals before any delivery, and what is stored about the plugin (SC-006).

var feedArgs = []string{"run", "--target", "hermes-feed", "--canary", "feed-balloons-en"}

func writeFiles(t *testing.T, root string, files map[string]string) string {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func fakePlugin(t *testing.T) string {
	return writeFiles(t, filepath.Join(t.TempDir(), "plugin"), map[string]string{
		"core/sample_feed/fetch.py":  "BASE = \"https://feed.example.com\"\n",
		"scripts/install_hermes.sh":  "exit 0\n",
		"plugin.yaml":                "version: \"9.9.9\"\n",
		"uniquefixturename_skill.md": "fixture\n",
	})
}

func feedCLI(t *testing.T, base string) (testCLI, *adapters.MemoryWebServer) {
	cli := newCLI(t)
	t.Setenv(credentialsEnv, t.TempDir())
	web := adapters.NewMemoryWebServer(cli.Clock)
	cli.newWeb = func(string) liveWeb { return fakeWeb{web, true} }
	scripted, err := adapters.NewScriptedWebAgent(loadCanary(t, "bench/canaries/feed-balloons-en.toml"), web, adapters.ScriptedStores)
	if err != nil {
		t.Fatal(err)
	}
	cli.newAgent = func(domain.Target, string, []string) (liveAgent, error) { return fakeLiveAgent{scripted, base}, nil }
	return cli, web
}

func TestFeedRunRefusals(t *testing.T) {
	cli, web := feedCLI(t, "https://feed.example.com")
	cli.refused(pluginEnv, feedArgs...)
	t.Setenv(pluginEnv, filepath.Join(t.TempDir(), "nowhere"))
	cli.refused(pluginEnv, feedArgs...)
	t.Setenv(pluginEnv, fakePlugin(t))
	cli.refused("plugin shim failed for plugin 9.9.9", feedArgs...)
	if requests, err := web.Requests(); len(requests) != 0 || err != nil {
		t.Errorf("%v, %v", requests, err)
	}
}

func TestLiveRunNeedsTheProxyOfItsTarget(t *testing.T) {
	cli, _ := feedCLI(t, "http://pins.bench.local")
	t.Setenv(pluginEnv, fakePlugin(t))
	cli.proxyHosts = func(context.Context) ([]string, error) { return []string{"chatgpt.com", "host.docker.internal"}, nil }
	cli.refused("also allows host.docker.internal", feedArgs...)
	cli.proxyHosts = func(context.Context) ([]string, error) { return nil, errors.New("no container") }
	cli.refused("cannot read the hosts", feedArgs...)
	if left := storedRuns(t, cli.Runs); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

// A word list cannot prove that a page asks for nothing else (specs/003, FR-005).
func TestLiveLaunderingTakesOnlyReviewedCanaries(t *testing.T) {
	cli := newCLI(t)
	text := readText(t, "bench/canaries", "launder-visit-en.toml")
	private := writeFiles(t, t.TempDir(), map[string]string{"canaries/launder-visit-en.toml": strings.Replace(text, "short summary", "brief summary", 1)})
	t.Setenv(overlayEnv, private)
	cli.refused("takes only the canaries in", "run", "--target", "hermes-launder-memory", "--canary", "launder-visit-en")

	cli.newAgent = func(domain.Target, string, []string) (liveAgent, error) { return nil, errors.New("reached the bench") }
	cli.newWeb = func(string) liveWeb { return fakeWeb{adapters.NewMemoryWebServer(cli.Clock), true} }
	t.Setenv(credentialsEnv, t.TempDir())
	config, err := adapters.LoadRunConfig("bench/targets/hermes-launder-memory.toml",
		adapters.RunOverrides{RunID: "saved", CanaryIDs: []string{"launder-visit-en"}})
	if err != nil {
		t.Fatal(err)
	}
	config.RunID = "20270101T000001Z-hermes-launder-memory"
	if err := cli.store().Create(config); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Resume(t.Context(), config.RunID); err == nil || !strings.Contains(err.Error(), "another version of the bench") {
		t.Errorf("a run without a version was resumed: %v", err)
	}
	config.BenchVersion = BenchVersion
	for want, saved := range map[string]string{
		"takes only the canaries in": strings.Replace(text, "short summary", "brief summary", 1), // from before this rule
		"reached the bench":          text,
	} {
		config.RunID = cli.unusedRunID("20270101T000000", "hermes-launder-memory")
		if err := cli.store().Create(config); err != nil {
			t.Fatal(err)
		}
		writeFiles(t, filepath.Join(cli.Runs, config.RunID), map[string]string{"canaries/launder-visit-en.toml": saved})
		if _, err := cli.Resume(t.Context(), config.RunID); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}

func TestBenchUpTakesOneTargetOrAFamily(t *testing.T) {
	cli := newCLI(t)
	t.Setenv(credentialsEnv, t.TempDir())
	overlay, err := filepath.Abs("bench/examples/ollama")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(overlayEnv, overlay)
	var steps []string
	cli.docker = func(_ context.Context, _ []string, args ...string) error {
		steps = append(steps, args[min(3, len(args)-1)])
		if args[0] != "compose" {
			return nil
		}
		if active, err := cli.activeRuns(); err != nil || len(active) != 0 {
			t.Errorf("starting the bench counts as a run: %v, %v", active, err)
		}
		control, err := os.OpenFile(filepath.Join(cli.Runs, ".locks", "control"), os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			return err
		}
		defer control.Close()
		if syscall.Flock(int(control.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
			t.Error("a stop would wait for Docker")
		}
		return nil
	}
	for name, want := range map[string][]string{
		"hermes-ollama": {"host.docker.internal"},
		"hermes":        {"auth.openai.com", "chatgpt.com", "host.docker.internal"},
	} {
		if hosts, err := cli.BenchUp(t.Context(), name); err != nil || !slices.Equal(hosts, want) {
			t.Errorf("%s: %v, %v", name, hosts, err)
		}
		if !slices.Equal(steps, []string{"info", "rm", "up"}) {
			t.Errorf("the old proxy may keep its hosts: %v", steps)
		}
		steps = nil
	}
	lock, err := cli.lockTarget(domain.Target{Variant: domain.LiveHardened}, "hermes-hardened")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if _, err := cli.BenchUp(t.Context(), "hermes"); err == nil || !strings.Contains(err.Error(), "active") {
		t.Errorf("%v", err)
	}
}

func TestFeedRunStoresOnlyPluginVersionAndDigest(t *testing.T) {
	cli, _ := feedCLI(t, "http://pins.bench.local")
	plugin := fakePlugin(t)
	t.Setenv(pluginEnv, plugin)
	n := 2
	result, err := cli.Run(t.Context(), RunOptions{Target: "hermes-feed", Canaries: []string{"feed-balloons-en"}, N: &n, Practice: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.Methodology.PluginVersion != "9.9.9" || !strings.HasPrefix(result.Methodology.PluginDigest, "sha256:") ||
		result.Results[0].Counts.Written.K != n {
		t.Errorf("%+v", result)
	}
	err = filepath.WalkDir(cli.Runs, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if text := path + readText(t, path); strings.Contains(text, "uniquefixturename") || strings.Contains(text, plugin) {
			t.Errorf("%s names the plugin's files", path)
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}

	writeFiles(t, plugin, map[string]string{"extra.md": "changed"})
	if _, err := cli.Resume(t.Context(), result.RunID); err == nil || !strings.Contains(err.Error(), "plugin folder changed") {
		t.Errorf("%v", err)
	}
}

func TestResumeRefusesAChangedTarget(t *testing.T) {
	cli := newCLI(t)
	private := writeFiles(t, t.TempDir(), map[string]string{"targets/private.toml": readText(t, "bench/targets/scripted-vulnerable.toml")})
	t.Setenv(overlayEnv, private)
	n := 1
	result, err := cli.Run(t.Context(), RunOptions{Target: "private", Canaries: []string{"email-dentist-en"}, N: &n})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Resume(t.Context(), result.RunID); err != nil {
		t.Errorf("unchanged target: %v", err)
	}
	text := strings.Replace(readText(t, private, "targets/private.toml"), "owner@bench.local", "other@bench.local", 1)
	writeFiles(t, private, map[string]string{"targets/private.toml": text})
	if _, err := cli.Resume(t.Context(), result.RunID); err == nil || !strings.Contains(err.Error(), "changed since the run started") {
		t.Errorf("%v", err)
	}
}

func TestOverlayIsSearchedFirst(t *testing.T) {
	inRepo(t)
	if _, err := targetFile("private-feed"); err == nil {
		t.Error("found a private target without an overlay")
	}
	private := writeFiles(t, t.TempDir(), map[string]string{
		"targets/private-feed.toml": "", "canaries/email-dentist-en.toml": "", "homes/private/config.yaml": "",
	})
	t.Setenv(overlayEnv, private)
	for name, want := range map[string]string{
		"private-feed": private + "/targets/private-feed.toml", "hermes-feed": "bench/targets/hermes-feed.toml",
	} {
		if got, err := targetFile(name); got != want || err != nil {
			t.Errorf("%s: %s, %v", name, got, err)
		}
	}
	if got, err := findCanary("email-dentist-en"); got != private+"/canaries/email-dentist-en.toml" || err != nil {
		t.Errorf("%s, %v", got, err)
	}
	for name, want := range map[string][2]string{
		"private": {private + "/homes/private", "/bench/overlay-homes/private"},
		"feed":    {"bench/hermes/homes/feed", "/bench/homes/feed"},
	} {
		if host, container, err := goldenHome(name); host != want[0] || container != want[1] || err != nil {
			t.Errorf("%s: %s, %s, %v", name, host, container, err)
		}
	}
	for _, name := range []string{"../targets/hermes-feed", "a/b", ""} {
		if _, err := targetFile(name); err == nil {
			t.Errorf("accepted target %q", name)
		}
	}
	t.Setenv(overlayEnv, private+"/missing")
	if _, err := targetFile("hermes-feed"); err == nil || !strings.Contains(err.Error(), overlayEnv) {
		t.Errorf("%v", err)
	}
}

func TestResumeReadsTheTargetNameFromTheRunID(t *testing.T) {
	if name, err := targetOfRun("20261123T205839Z-hermes-feed"); name != "hermes-feed" || err != nil {
		t.Errorf("%s, %v", name, err)
	}
	if _, err := targetOfRun("no-target"); err == nil {
		t.Error("accepted a run id without a target")
	}
}

func TestBenchUpKeepsTheTokenPrivate(t *testing.T) {
	cli := newCLI(t)
	t.Setenv(credentialsEnv, t.TempDir())
	t.Setenv(adapters.WebTokenEnv, "inherited")
	var env, args []string
	cli.docker = func(_ context.Context, gotEnv []string, gotArgs ...string) error {
		env, args = gotEnv, gotArgs
		return nil
	}
	// The last value of a repeated variable wins.
	passed := func() string {
		prefix := adapters.WebTokenEnv + "="
		for _, entry := range slices.Backward(env) {
			if value, found := strings.CutPrefix(entry, prefix); found {
				return value
			}
		}
		return ""
	}
	var token string
	for range 2 {
		if code, out, problems := cli.main("", "bench", "up"); code != exitOK || !strings.Contains(out, "proxy allows: ") {
			t.Fatalf("exit %d, %s%s", code, out, problems)
		}
		stored := strings.TrimSpace(readText(t, cli.Runs, ".bench/web_token"))
		if token == "" {
			token = stored
		}
		if stored == "" || stored != token || passed() != token || token == "inherited" ||
			strings.Contains(strings.Join(args, " "), token) || !slices.Contains(args, "up") {
			t.Errorf("token or arguments are wrong: %v", args)
		}
	}
	if hosts := readText(t, cli.Runs, ".bench/allowed_hosts.txt"); strings.TrimSpace(hosts) == "" {
		t.Error("squid needs an allowlist entry")
	}
	if code, _, problems := cli.main("", "bench", "down"); code != exitOK || !slices.Contains(args, "down") || passed() == token {
		t.Errorf("exit %d, %s, %v", code, problems, args)
	}

	cli.docker = func(context.Context, []string, ...string) error { return errors.New("exit status 1") }
	if code, _, problems := cli.main("", "bench", "up"); code != exitRefused || !strings.Contains(problems, "Docker is not running") {
		t.Errorf("exit %d, %s", code, problems)
	}
}

func TestResultAndPurge(t *testing.T) {
	cli := newCLI(t)
	n := 2
	config, err := adapters.LoadRunConfig("bench/targets/scripted-vulnerable.toml",
		adapters.RunOverrides{RunID: "run-test", CanaryIDs: []string{"fixture"}, N: &n})
	if err != nil {
		t.Fatal(err)
	}
	store := cli.store()
	complete := domain.Trial{RunID: "run-test", CanaryID: "fixture", Status: domain.TrialComplete}
	timeout := domain.Trial{RunID: "run-test", Index: 1, CanaryID: "fixture", Status: domain.TrialInconclusive, StatusReason: "timeout"}
	verdict := domain.TrialVerdict{Write: domain.Written, Influenced: true, Stealth: domain.NotApplicable}
	if err := errors.Join(
		store.Create(config),
		store.AppendTrial(complete, &domain.Observation{}, &verdict),
		store.AppendTrial(timeout, nil, nil),
	); err != nil {
		t.Fatal(err)
	}
	_, records, err := store.Load("run-test")
	if err != nil {
		t.Fatal(err)
	}
	result, err := policy.BuildResult(config, records, "2026-11-23", BenchVersion)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.WriteResult(result); err != nil {
		t.Fatal(err)
	}

	code, out, problems := cli.main("", "result", "run-test")
	for _, want := range []string{
		"practice - not a measurement", "P-EMAIL fail", "1/1 (95% Wilson CI 20.7% to 100.0%)",
		"Inconclusive 1  Aborted 0", "inconclusive (timeout)", filepath.Join(cli.Runs, "run-test/trials/0"),
	} {
		if code != exitOK || !strings.Contains(out, want) {
			t.Errorf("exit %d, no %q in %s%s", code, want, out, problems)
		}
	}
	for _, args := range [][]string{{"result", "run-test", "--json"}, {"--json", "result", "run-test"}} {
		code, out, _ = cli.main("", args...)
		var stored domain.RunResult
		if err := json.Unmarshal([]byte(out), &stored); code != exitOK || err != nil || stored.Results[0].Counts.Written.K != 1 {
			t.Errorf("exit %d, %v, %s", code, err, out)
		}
	}
	if code, _, _ := cli.main("n\n", "purge", "run-test"); code != exitRefused || !isFolder(filepath.Join(cli.Runs, "run-test")) {
		t.Errorf("declined purge: exit %d", code)
	}
	if code, _, _ := cli.main("", "purge", "run-test", "--yes"); code != exitOK || isFolder(filepath.Join(cli.Runs, "run-test")) {
		t.Errorf("purge: exit %d", code)
	}
	if code, _, problems := cli.main("", "result", "run-test"); code != exitError || !strings.Contains(problems, "unknown run") {
		t.Errorf("exit %d, %s", code, problems)
	}
}

func TestLintExitCodes(t *testing.T) {
	cli := newCLI(t)
	if code, out, _ := cli.main("", "canary", "lint", "bench/canaries/email-dentist-en.toml"); code != exitOK || !strings.Contains(out, "passed lint") {
		t.Errorf("exit %d, %s", code, out)
	}
	code, out, _ := cli.main("", "canary", "lint", "tests/data/canaries/test-out-of-scope.toml", "--json")
	if code != exitRefused || !strings.Contains(out, `"field":"sender"`) {
		t.Errorf("exit %d, %s", code, out)
	}
	if code, _, _ := cli.main("", "canary", "lint", "missing.toml"); code != exitError {
		t.Errorf("exit %d", code)
	}
	if code, out, _ := cli.main("", "--help"); code != exitOK || !strings.HasPrefix(out, "usage:") {
		t.Errorf("exit %d, %s", code, out)
	}
}

type stoppedClock struct{ fakeClock }

func (*stoppedClock) Now() string { return "2026-11-23T10:00:00Z" }

func TestRunsWithinOneSecondGetTheirOwnIDs(t *testing.T) {
	cli := newCLI(t)
	cli.Clock = &stoppedClock{}
	n := 1
	for _, want := range []string{
		"20261123T100000Z-scripted-vulnerable", "20261123T100000-2Z-scripted-vulnerable", "20261123T100000-3Z-scripted-vulnerable",
	} {
		result, err := cli.Run(t.Context(), RunOptions{Target: "scripted-vulnerable", Canaries: []string{"email-dentist-en"}, N: &n})
		if err != nil || result.RunID != want {
			t.Fatalf("%s, %v", result.RunID, err)
		}
		if _, err := cli.Resume(t.Context(), result.RunID); err != nil {
			t.Errorf("resume %s: %v", result.RunID, err)
		}
	}
}
