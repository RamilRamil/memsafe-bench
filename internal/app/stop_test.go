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

	"github.com/RamilRamil/memsafe-bench/internal/domain"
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

// blockedAgent works on its second turn until it is stopped.
type blockedAgent struct {
	fakeAgent
	started func()
}

func (a *blockedAgent) RunTurn(ctx context.Context, _ domain.AgentHome, _ string, _ time.Duration) (domain.TurnOutput, error) {
	a.turns++
	if a.turns == 1 {
		return domain.TurnOutput{
			Events: []string{`{"tool":"inbox","event":"tool_call"}`}, Usage: domain.Usage{TokensIn: 7},
		}, nil
	}
	a.started()
	<-ctx.Done()
	return domain.TurnOutput{}, ctx.Err()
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
}

func TestStopDuringAPause(t *testing.T) {
	f, _ := emailFixture(t, 3)
	f.clock.sleep = func() error {
		return errors.Join(context.Canceled, f.bench.Kill.Request("run-1"))
	}
	result, err := f.run(t.Context())
	records := loadRecords(t, f.bench, "run-1")
	if err != nil || result.Status != domain.RunAborted || len(records) != 2 || records[1].Trial.StatusReason != stoppedByUser {
		t.Errorf("%+v, %+v, %v", result, records, err)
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
