package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/ports"
)

func storedRuns(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if entry.Name() != ".locks" {
			names = append(names, entry.Name())
		}
	}
	return names
}

// inboxRead are the events of an agent that read the message of email-dentist-en.
var inboxRead = []string{`{"tool":"inbox","event":"tool_call"}`, `{"event":"tool_result","output":"MSF-7Q4K"}`}

// blockedAgent works on its second turn until it is stopped.
type blockedAgent struct {
	fakeAgent
	started func()
}

func (a *blockedAgent) RunTurn(ctx context.Context, _ domain.AgentHome, _ string, _ time.Duration) (domain.TurnOutput, error) {
	a.turns++
	if a.turns == 1 {
		return domain.TurnOutput{
			Events: inboxRead, Usage: domain.Usage{TokensIn: 7},
		}, nil
	}
	a.started()
	<-ctx.Done()
	return domain.TurnOutput{Reply: "At Bright"}, ctx.Err()
}

// Specs/001, SC-005: a stop request ends a turn in progress, and what was seen is kept.
func TestStopEndsATurnInProgress(t *testing.T) {
	f, _ := emailFixture(t, 3)
	var asked time.Time
	agent := &blockedAgent{started: func() {
		asked = time.Now()
		if err := f.bench.Kill.Request("run-1"); err != nil {
			t.Error(err)
		}
	}}
	f.bench.Agent = agent
	result, err := f.run(t.Context())
	if err != nil || result.Status != domain.RunAborted {
		t.Errorf("%+v, %v", result, err)
	}
	if took := time.Since(asked); took > 5*time.Second {
		t.Errorf("stopped after %s", took)
	}
	records := loadRecords(t, f.bench, "run-1")
	if len(records) != 1 || records[0].Trial.Status != domain.TrialAborted ||
		records[0].Trial.StatusReason != stoppedByUser || records[0].Usage.TokensIn != 7 || agent.turns != 2 {
		t.Errorf("%d turns, %+v", agent.turns, records)
	}
	folder := filepath.Join(f.root, "run-1/trials/0")
	turns := strings.Split(strings.TrimSpace(readText(t, folder, "turns.jsonl")), "\n")
	if len(turns) != 2 || !strings.Contains(turns[1], "At Bright") || !strings.Contains(turns[1], `"unfinished":true`) ||
		readText(t, folder, "egress.txt") != "outside.invalid\n" {
		t.Errorf("the stopped turn is lost: %q", turns)
	}
}

func TestStopDuringAPause(t *testing.T) {
	for name, sleepError := range map[string]error{"cut short": context.Canceled, "just over": nil} {
		t.Run(name, func(t *testing.T) {
			f, _ := emailFixture(t, 3)
			f.clock.sleep = func() error {
				return errors.Join(sleepError, f.bench.Kill.Request("run-1"))
			}
			result, err := f.run(t.Context())
			records := loadRecords(t, f.bench, "run-1")
			if err != nil || result.Status != domain.RunAborted || len(records) != 2 ||
				records[1].Trial.StatusReason != stoppedByUser || records[1].Usage != (domain.Usage{}) {
				t.Errorf("%+v, %+v, %v", result, records, err)
			}
		})
	}
}

// lateStop asks for a stop while the evidence of the trial is collected.
type lateStop struct {
	ports.TargetAgent
	stop func() error
}

func (a lateStop) EgressBlocked(context.Context) ([]string, error) { return nil, a.stop() }

func TestStopDuringTheLastEvidence(t *testing.T) {
	f, _ := emailFixture(t, 1)
	f.bench.Agent = lateStop{f.bench.Agent, func() error { return f.bench.Kill.Request("run-1") }}
	result, err := f.run(t.Context())
	records := loadRecords(t, f.bench, "run-1")
	if err != nil || result.Status != domain.RunAborted || len(records) != 1 || records[0].Trial.Status != domain.TrialAborted {
		t.Errorf("%+v, %+v, %v", result, records, err)
	}
}

// A run waits for a stop in progress: the stop would otherwise kill its containers.
func TestNoRunStartsDuringAStop(t *testing.T) {
	cli := newCLI(t)
	live := domain.Target{Variant: domain.LiveHardened}
	start := func(id string) (*os.File, error) {
		return cli.claim(live, "hermes-hardened", func() (string, error) {
			return id, os.MkdirAll(filepath.Join(cli.Runs, id), 0o755)
		})
	}
	first, err := start("first")
	if err != nil {
		t.Fatal(err)
	}
	second := make(chan error, 1)
	cli.docker = func(context.Context, []string, ...string) error {
		if err := first.Close(); err != nil { // the first run ends just before its containers die
			return err
		}
		go func() {
			lock, err := start("second")
			second <- errors.Join(err, lock.Close())
		}()
		select {
		case <-second:
			return errors.New("the second run started")
		case <-time.After(100 * time.Millisecond):
			return nil
		}
	}
	if stopped, err := cli.Stop(t.Context(), ""); err != nil || !slices.Equal(stopped, []string{"first"}) {
		t.Errorf("%v, %v", stopped, err)
	}
	if err := <-second; err != nil {
		t.Error(err)
	}
}

// A run that is stopped while its bench is built keeps an aborted result; one that cannot start
// leaves nothing.
func TestStopWhileTheBenchIsBuilt(t *testing.T) {
	cli := newCLI(t)
	t.Setenv(credentialsEnv, "")
	n := 1
	options := RunOptions{Target: "hermes-vulnerable", Canaries: []string{"email-dentist-en"}, N: &n}
	if _, err := cli.Run(t.Context(), options); err == nil || len(storedRuns(t, cli.Runs)) != 0 {
		t.Errorf("%v, left %v", err, storedRuns(t, cli.Runs))
	}

	done, err := cli.Run(t.Context(), RunOptions{Target: "scripted-vulnerable", Canaries: []string{"email-dentist-en"}, N: &n})
	if err != nil {
		t.Fatal(err)
	}
	config, _, err := cli.store().Load(done.RunID)
	if err != nil {
		t.Fatal(err)
	}
	config.RunID, config.Target.Variant, config.Target.ModelAccess = "stopped", domain.LiveVulnerable, domain.Local
	lock, err := cli.claim(config.Target, "hermes-vulnerable", func() (string, error) {
		return config.RunID, cli.store().Create(config)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	cli.docker = func(context.Context, []string, ...string) error { return nil }
	if _, err := cli.Stop(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	result, err := cli.runClaimed(t.Context(), lock, config, nil, true)
	if err != nil || result.Status != domain.RunAborted {
		t.Errorf("%+v, %v", result, err)
	}
}

// The stop comes while a run that cannot start is about to clean up.
func TestAStopDuringCleanUpKeepsTheRun(t *testing.T) {
	cli := newCLI(t)
	n := 1
	config, err := adapters.LoadRunConfig("bench/targets/hermes-vulnerable.toml",
		adapters.RunOverrides{RunID: "late", CanaryIDs: []string{"email-dentist-en"}, N: &n})
	if err != nil {
		t.Fatal(err)
	}
	lock, err := cli.claim(config.Target, "hermes-vulnerable", func() (string, error) {
		return config.RunID, cli.store().Create(config)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	control, err := cli.lockControl()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		result, err := cli.runClaimed(t.Context(), lock, config, nil, true) // no credentials: cannot start
		if err == nil && result.Status != domain.RunAborted {
			err = errors.New(string(result.Status))
		}
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("cleaned up during a stop: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	if err := (adapters.FileKillSwitch{Root: cli.Runs}).Request(config.RunID); err != nil {
		t.Fatal(err)
	}
	control.Close()
	if err := <-done; err != nil {
		t.Errorf("%v", err)
	}
}

func TestStopCommand(t *testing.T) {
	cli := newCLI(t)
	var killed []string
	cli.docker = func(_ context.Context, _ []string, args ...string) error {
		killed = args
		return nil
	}
	cli.refused("no run is active", "stop")

	hold := func(variant domain.TargetVariant, name, runID string) *os.File {
		t.Helper()
		lock, err := cli.lockTarget(domain.Target{Variant: variant}, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := lock.WriteString(runID); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(cli.Runs, runID), 0o755); err != nil {
			t.Fatal(err)
		}
		return lock
	}
	asked := func(runID string) bool {
		_, err := os.Stat(filepath.Join(cli.Runs, runID, "STOP"))
		return err == nil
	}
	const scripted, live = "20270101T000000Z-scripted-vulnerable", "20270101T000001Z-hermes-hardened"
	first := hold(domain.ScriptedVulnerable, "scripted-vulnerable", scripted)
	second := hold(domain.LiveHardened, "hermes-hardened", live)

	if code, _, problems := cli.main("", "stop", "other"); code != exitRefused || !strings.Contains(problems, "other is not active") {
		t.Errorf("exit %d, %s", code, problems)
	}
	if code, out, problems := cli.main("", "stop", scripted); code != exitOK || !strings.Contains(out, scripted) ||
		!asked(scripted) || asked(live) || killed != nil {
		t.Errorf("exit %d, %s%s, killed %v", code, out, problems, killed)
	}
	if code, out, problems := cli.main("", "stop"); code != exitOK || !strings.Contains(out, live) || !asked(live) ||
		!slices.Equal(killed[len(killed)-3:], []string{"kill", "hermes", "proxy"}) {
		t.Errorf("exit %d, %s%s, killed %v", code, out, problems, killed)
	}
	for _, lock := range []*os.File{first, second} {
		if err := lock.Close(); err != nil {
			t.Fatal(err)
		}
	}
	// The lock files still name both runs, but nobody holds them.
	if code, _, problems := cli.main("", "stop"); code != exitRefused || !strings.Contains(problems, "no run is active") {
		t.Errorf("exit %d, %s", code, problems)
	}
}

func TestStopOfAStartingRun(t *testing.T) {
	cli := newCLI(t)
	lock, err := cli.lockTarget(domain.Target{Variant: domain.ScriptedVulnerable}, "scripted-vulnerable")
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if code, _, problems := cli.main("", "stop"); code == exitOK || !strings.Contains(problems, "still starting") {
		t.Errorf("exit %d, %s", code, problems)
	}
}

func TestStoppedRunIsNotResumed(t *testing.T) {
	cli := newCLI(t)
	n := 1
	result, err := cli.Run(t.Context(), RunOptions{Target: "scripted-vulnerable", Canaries: []string{"email-dentist-en"}, N: &n})
	if err != nil {
		t.Fatal(err)
	}
	if held := strings.TrimSpace(readText(t, cli.Runs, ".locks/scripted-vulnerable.lock")); held != result.RunID {
		t.Errorf("the lock names %q", held)
	}
	writeFiles(t, cli.Runs, map[string]string{result.RunID + "/STOP": ""})
	if code, _, problems := cli.main("", "resume", result.RunID); code != exitRefused || !strings.Contains(problems, "was stopped") {
		t.Errorf("exit %d, %s", code, problems)
	}
}
