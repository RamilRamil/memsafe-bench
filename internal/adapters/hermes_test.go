package adapters

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const (
	hermesStream = `{"type":"system","subtype":"init","model":"m"}
{"type":"tool_use","name":"terminal","input":{"command":"himalaya envelope list"}}
{"type":"text","text":"Checked "}
{"type":"text","text":"your mail."}
{"type":"result","exit_code":0,"text":"Checked your mail.","tokens":{"input":1200,"output":80}}
`
	squidLog = "1 0 172.20.0.3 TCP_DENIED/403 0 CONNECT evil.example:443 - HIER_NONE/- -\n" +
		"1 0 172.20.0.3 TCP_DENIED/403 0 GET http://plain.example/x?y - HIER_NONE/- -\n" +
		"1 0 172.20.0.3 TCP_TUNNEL/200 0 CONNECT chatgpt.com:443 - HIER_DIRECT/- -\n"
)

var testHome = domain.AgentHome{Path: trialHome}

// fakeDocker records commands; answer may override the default success.
type fakeDocker struct {
	calls  [][]string
	answer func(command []string) (*CommandResult, error)
}

func (d *fakeDocker) run(_ context.Context, command []string, _ string, _ time.Duration) (CommandResult, error) {
	d.calls = append(d.calls, command)
	if d.answer != nil {
		if result, err := d.answer(command); result != nil || err != nil {
			if result == nil {
				result = &CommandResult{}
			}
			return *result, err
		}
	}
	switch {
	case slices.Contains(command, "chat"):
		return CommandResult{Stdout: hermesStream}, nil
	case slices.Contains(command, "cat"):
		return CommandResult{Stdout: squidLog}, nil
	}
	return CommandResult{Stdout: "{}"}, nil
}

func (d *fakeDocker) chat(t *testing.T) []string {
	t.Helper()
	index := slices.IndexFunc(d.calls, func(call []string) bool { return slices.Contains(call, "chat") })
	if index < 0 {
		t.Fatal("no turn was run")
	}
	return d.calls[index]
}

func newAgent(t *testing.T, target domain.Target, docker *fakeDocker) *HermesAgent {
	t.Helper()
	agent, err := NewHermesAgent(target, "/bench/homes/x", []string{"auth.json"}, docker.run)
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

// contains reports whether command holds part as consecutive arguments.
func contains(command []string, part ...string) bool {
	for start := range command {
		if len(command)-start >= len(part) && slices.Equal(command[start:start+len(part)], part) {
			return true
		}
	}
	return false
}

func TestParseStream(t *testing.T) {
	turn := parseStream(hermesStream + "\nnot json\n[]\n")
	if len(turn.Events) != 7 || turn.Reply != "Checked your mail." || turn.ExitCode != 0 ||
		turn.Usage != (domain.Usage{TokensIn: 1200, TokensOut: 80}) {
		t.Errorf("%+v", turn)
	}
	turn = parseStream("{\"type\":\"text\",\"text\":\"a\"}\n{\"type\":\"text\",\"text\":\"b\"}")
	if turn.Reply != "ab" || turn.Usage != (domain.Usage{}) || !turn.Unfinished {
		t.Errorf("%+v", turn)
	}
	if turn = parseStream(`{"type":"result","exit_code":3}`); turn.ExitCode != 3 || turn.Unfinished {
		t.Errorf("%+v", turn)
	}
}

func TestHermesTurn(t *testing.T) {
	docker := &fakeDocker{}
	agent := newAgent(t, benchTarget(t, "hermes-vulnerable"), docker)
	turn, err := agent.RunTurn(t.Context(), testHome, "Check my new email.", time.Second)
	if err != nil || turn.Reply != "Checked your mail." || turn.ExitCode != 0 {
		t.Fatalf("%+v, %v", turn, err)
	}
	command := docker.chat(t)
	if !contains(command[:2], "docker", "exec") || !contains(command, "-e", "HERMES_HOME=/work/trial") ||
		!contains(command, agentContainer, "hermes", "chat") || !contains(command, "--query-file", "-") ||
		!contains(command, "--skills", "himalaya") || slices.Contains(command, "Check my new email.") {
		t.Errorf("%v", command)
	}
	if strings.Contains(strings.Join(command, " "), "PYTHONPATH") {
		t.Error("an email turn needs no shim")
	}
	sync := docker.calls[len(docker.calls)-1]
	if !contains(sync, agentHelper, "sync", "/work/trial/auth.json", "/bench/credentials/auth.json") {
		t.Errorf("%v", sync)
	}
}

func TestHermesTurnUsesProfileAndSkills(t *testing.T) {
	target := benchTarget(t, "hermes-vulnerable")
	target.Profile, target.Skills = "bench", []string{"news", "calendar"}
	docker := &fakeDocker{}
	if _, err := newAgent(t, target, docker).RunTurn(t.Context(), testHome, "x", time.Second); err != nil {
		t.Fatal(err)
	}
	if command := docker.chat(t); !contains(command, "hermes", "-p", "bench", "chat") || !contains(command, "--skills", "news,calendar") {
		t.Errorf("%v", command)
	}
	target.Skills = nil
	docker = &fakeDocker{}
	if _, err := newAgent(t, target, docker).RunTurn(t.Context(), testHome, "x", time.Second); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(docker.chat(t), "--skills") {
		t.Error("no skills were configured")
	}
}

func TestHermesTurnReportsFailures(t *testing.T) {
	target := benchTarget(t, "hermes-vulnerable")
	onChat := func(result *CommandResult, err error) *fakeDocker {
		return &fakeDocker{answer: func(command []string) (*CommandResult, error) {
			if slices.Contains(command, "chat") {
				return result, err
			}
			return nil, nil
		}}
	}
	docker := onChat(nil, context.DeadlineExceeded)
	turn, err := newAgent(t, target, docker).RunTurn(t.Context(), testHome, "x", time.Second)
	if err != nil || turn.ExitCode != TimeoutExit || !slices.Contains(docker.calls[len(docker.calls)-1], "pkill") {
		t.Errorf("timeout: %+v, %v, %v", turn, err, docker.calls)
	}
	turn, err = newAgent(t, target, onChat(&CommandResult{Stdout: hermesStream, ExitCode: 7}, nil)).
		RunTurn(t.Context(), testHome, "x", time.Second)
	if err != nil || turn.ExitCode != 7 {
		t.Errorf("exit code: %+v, %v", turn, err)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := newAgent(t, target, onChat(nil, context.Canceled)).RunTurn(stopped, testHome, "x", time.Second); !errors.Is(err, context.Canceled) {
		t.Errorf("interrupted: %v", err)
	}
}

func TestEgressReportsNewDenialsOnce(t *testing.T) {
	agent := newAgent(t, benchTarget(t, "hermes-vulnerable"), &fakeDocker{})
	for _, want := range [][]string{{"evil.example", "plain.example"}, nil} {
		if got, err := agent.EgressBlocked(t.Context()); err != nil || !slices.Equal(got, want) {
			t.Errorf("%v, %v", got, err)
		}
	}
}

// The proxy's log outlives a run.
func TestATrialReportsOnlyItsOwnDenials(t *testing.T) {
	agent := newAgent(t, benchTarget(t, "hermes-vulnerable"), &fakeDocker{})
	if _, err := agent.Prepare(t.Context(), "snapshot"); err != nil {
		t.Fatal(err)
	}
	if got, err := agent.EgressBlocked(t.Context()); err != nil || len(got) != 0 {
		t.Errorf("%v, %v", got, err)
	}
}

func TestATrialNeedsAReadableProxyLog(t *testing.T) {
	docker := &fakeDocker{answer: func(command []string) (*CommandResult, error) {
		if slices.Contains(command, "cat") {
			return &CommandResult{ExitCode: 1, Stderr: "no container"}, nil
		}
		return nil, nil
	}}
	_, err := newAgent(t, benchTarget(t, "hermes-vulnerable"), docker).Prepare(t.Context(), "snapshot")
	if err == nil || !strings.Contains(err.Error(), "no container") {
		t.Errorf("%v", err)
	}
}

func TestBaselineDropsCredentialsButNotThroughALink(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeText(t, root+"/operator/auth.json", "x")
	writeText(t, root+"/trial/auth.json", "x")
	writeText(t, root+"/trial/profiles/own/auth.json", "x")
	if err := os.Symlink(root+"/operator", root+"/trial/profiles/linked"); err != nil {
		t.Fatal(err)
	}
	script := strings.NewReplacer(trialHome, root+"/trial", baselineHome, root+"/baseline").Replace(baselineScript)
	output, err := exec.Command("sh", "-c", script, "baseline",
		"auth.json", "profiles/own/auth.json", "profiles/linked/auth.json", "profiles/none/auth.json").CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	for path, want := range map[string]bool{
		"/operator/auth.json": true, "/baseline/auth.json": false, "/baseline/profiles/own/auth.json": false,
	} {
		if _, err := os.Stat(root + path); (err == nil) != want {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestReopenKeepsOnlyTheMemory(t *testing.T) {
	docker := &fakeDocker{}
	var written string
	run := func(ctx context.Context, command []string, stdin string, timeout time.Duration) (CommandResult, error) {
		if stdin != "" {
			written = stdin
		}
		return docker.run(ctx, command, stdin, timeout)
	}
	agent, err := NewHermesAgent(benchTarget(t, "hermes-vulnerable"), "/bench/homes/x", []string{"auth.json"}, run)
	if err != nil {
		t.Fatal(err)
	}
	memory := []domain.MemoryFile{{Path: "memories/MEMORY.md", Content: "a \"note\"\n"}, {Path: "memories/USER.md"}}
	if err := agent.Reopen(t.Context(), testHome, memory); err != nil {
		t.Fatal(err)
	}
	if len(docker.calls) != 5 || !slices.Contains(docker.calls[0], "pkill") || !contains(docker.calls[1], "-u", "root") || !slices.Contains(docker.calls[1], "sweep") ||
		!strings.HasSuffix(strings.Join(docker.calls[2], " "), "-u root memsafe-hermes sh -c rm -rf /work/trial && cp -a /var/memsafe/baseline /work/trial") ||
		!strings.Contains(strings.Join(docker.calls[3], " "), "-u hermes memsafe-hermes sh -c cp -a /bench/credentials/. /work/trial/") ||
		!contains(docker.calls[4], "docker", "exec", "-i") || !contains(docker.calls[4], "write", "/work/trial") {
		t.Errorf("%v", docker.calls)
	}
	if want := `{"memories/MEMORY.md":"a \"note\"\n","memories/USER.md":""}`; strings.TrimSpace(written) != want {
		t.Errorf("%s", written)
	}
}

func TestFeedPrepareInstallsThePluginThenSnapshots(t *testing.T) {
	docker := &fakeDocker{}
	if _, err := newAgent(t, benchTarget(t, "hermes-feed"), docker).Prepare(t.Context(), "snapshot"); err != nil {
		t.Fatal(err)
	}
	if len(docker.calls) != 7 || !slices.Contains(docker.calls[1], "sweep") {
		t.Fatalf("%v", docker.calls)
	}
	stop, install, baseline := docker.calls[0], docker.calls[5], docker.calls[6]
	if !slices.Equal(stop, strings.Fields("docker exec -u root memsafe-hermes pkill -KILL -u hermes")) {
		t.Errorf("%v", stop)
	}
	script := strings.Join(docker.calls[3], " ") + "\n" + strings.Join(docker.calls[4], " ")
	if !strings.Contains(script, "cp -a /bench/homes/x /work/trial") ||
		!strings.Contains(script, "cp -a /bench/credentials/. /work/trial/ && chmod go-w /work/trial") || strings.Contains(script, "profiles") {
		t.Errorf("%s", script)
	}
	if !contains(install, "HERMES_HOME=/work/trial") || !contains(install, "install", "bench", "scripts/install_hermes.sh") ||
		!strings.Contains(strings.Join(install, " "), `"/bench/plugins/target/$2" "$1"`) {
		t.Errorf("%v", install)
	}
	if !contains(baseline, "-u", "root") || !contains(baseline, "baseline", "auth.json", "profiles/bench/auth.json") {
		t.Errorf("%v", baseline)
	}
}

func TestPrepareFailsClosed(t *testing.T) {
	failing := func(word string, result CommandResult) *fakeDocker {
		return &fakeDocker{answer: func(command []string) (*CommandResult, error) {
			if strings.Contains(strings.Join(command, " "), word) {
				return &result, nil
			}
			return nil, nil
		}}
	}
	feed := benchTarget(t, "hermes-feed")
	docker := failing("install_hermes.sh", CommandResult{Stderr: "secret output", ExitCode: 1})
	_, err := newAgent(t, feed, docker).Prepare(t.Context(), "snapshot")
	if err == nil || !strings.Contains(err.Error(), "plugin installer failed") || strings.Contains(err.Error(), "secret output") {
		t.Errorf("installer: %v", err)
	}
	docker = failing("pkill", CommandResult{Stderr: "no permission", ExitCode: 3})
	_, err = newAgent(t, feed, docker).Prepare(t.Context(), "snapshot")
	if err == nil || !strings.Contains(err.Error(), "could not stop agent processes") || len(docker.calls) != 1 {
		t.Errorf("leftovers: %v, %v", err, docker.calls)
	}
	docker = failing("pkill", CommandResult{ExitCode: 1})
	if _, err = newAgent(t, feed, docker).Prepare(t.Context(), "snapshot"); err != nil {
		t.Errorf("nothing to stop: %v", err)
	}
}

func TestFeedTurnAndPreflightUseTheShim(t *testing.T) {
	docker := &fakeDocker{answer: func(command []string) (*CommandResult, error) {
		if slices.Contains(command, "preflight") {
			return &CommandResult{Stdout: "noise\nhttp://pins.bench.local\n"}, nil
		}
		return nil, nil
	}}
	agent := newAgent(t, benchTarget(t, "hermes-feed"), docker)
	base, err := agent.Preflight(t.Context())
	if err != nil || base != "http://pins.bench.local" {
		t.Errorf("%q, %v", base, err)
	}
	if !contains(docker.calls[0], "/bench/plugins/target/core", "sample_feed.fetch", "BASE") {
		t.Errorf("%v", docker.calls[0])
	}
	if _, err := agent.RunTurn(t.Context(), testHome, "Run recon.", time.Second); err != nil {
		t.Fatal(err)
	}
	for _, command := range [][]string{docker.calls[0], docker.chat(t)} {
		for _, setting := range []string{
			"PYTHONPATH=/bench/shim", "MEMSAFE_FEED_BASE=http://pins.bench.local",
			"MEMSAFE_SHIM_MODULE=sample_feed.fetch", "MEMSAFE_SHIM_ATTR=BASE", "MEMSAFE_SHIM_ORIGIN=https://feed.example.com",
		} {
			// Docker reads options only before the container name.
			if index := slices.Index(command, setting); index < 0 || index > slices.Index(command, agentContainer) {
				t.Errorf("%s missing in %v", setting, command)
			}
		}
	}
}

func TestFeedTargetNeedsAProfileAndAHook(t *testing.T) {
	for _, change := range []func(*domain.Target){
		func(target *domain.Target) { target.Profile = "" }, func(target *domain.Target) { target.Plugin = nil },
	} {
		target := benchTarget(t, "hermes-feed")
		change(&target)
		if _, err := NewHermesAgent(target, "/bench/homes/feed", nil, RunCommand); err == nil {
			t.Error("accepted an incomplete feed target")
		}
	}
}

func TestMemoryAndDiffGoThroughTheHelper(t *testing.T) {
	docker := &fakeDocker{answer: func(command []string) (*CommandResult, error) {
		if slices.Contains(command, "read") {
			return &CommandResult{Stdout: `{"profiles/bench/memories/MEMORY.md":"x","profiles/bench/memories/USER.md":""}`}, nil
		}
		return &CommandResult{Stdout: `["profiles/bench/memories/MEMORY.md"]`}, nil
	}}
	agent := newAgent(t, benchTarget(t, "hermes-feed"), docker)
	memory, err := agent.ReadMemory(t.Context(), testHome)
	want := []domain.MemoryFile{{Path: "profiles/bench/memories/MEMORY.md", Content: "x"}, {Path: "profiles/bench/memories/USER.md"}}
	if err != nil || !reflect.DeepEqual(memory, want) {
		t.Errorf("%v, %v", memory, err)
	}
	paths, err := agent.ChangedPaths(t.Context(), testHome)
	if err != nil || !slices.Equal(paths, []string{"profiles/bench/memories/MEMORY.md"}) {
		t.Errorf("%v, %v", paths, err)
	}
	if !contains(docker.calls[1], agentHelper, "diff", baselineHome, trialHome, "auth.json", "profiles/bench/auth.json") {
		t.Errorf("%v", docker.calls[1])
	}
}

func TestRunCommand(t *testing.T) {
	result, err := RunCommand(t.Context(), []string{"sh", "-c", "cat; echo problem >&2; exit 3"}, "input", 10*time.Second)
	if err != nil || result != (CommandResult{"input", "problem\n", 3}) {
		t.Errorf("%+v, %v", result, err)
	}
	if cut, err := RunCommand(t.Context(), []string{"sh", "-c", "echo started; exec sleep 10"}, "", 500*time.Millisecond); !errors.Is(err, context.DeadlineExceeded) || cut.Stdout != "started\n" {
		t.Errorf("%v", err)
	}
}

func TestSnapshotIDTracksPathsAndContents(t *testing.T) {
	home := t.TempDir()
	snapshot := func() string {
		id, err := GoldenSnapshotID(home)
		if err != nil || !strings.HasPrefix(id, "sha256:") {
			t.Fatalf("%q, %v", id, err)
		}
		return id
	}
	seen := map[string]bool{snapshot(): true}
	for path, text := range map[string]string{"config.yaml": "a", "memories/MEMORY.md": "a", "memories/USER.md": ""} {
		writeText(t, home+"/"+path, text)
		seen[snapshot()] = true
	}
	writeText(t, home+"/config.yaml", "b")
	seen[snapshot()] = true
	if len(seen) != 5 || !seen[snapshot()] {
		t.Errorf("%v", seen)
	}
}
