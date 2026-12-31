package app

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/adapters"
	"github.com/RamilRamil/memsafe-bench/internal/calc"
	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

func compactionFixture(t *testing.T, mode string, fillers int) (fixture, *adapters.MemoryWebServer, *adapters.ScriptedLaunderAgent) {
	t.Helper()
	f := newFixture(t, "scripted-launder-"+mode+"-compaction", "launder-visit-en", 1, func(config *domain.RunConfig) {
		config.Launder.ControlN = 1
		config.Launder.MaxFillerTurns = fillers
	})
	web := adapters.NewMemoryWebServer(f.clock)
	return f, web, adapters.NewScriptedLaunderAgent(f.canary, web, config(t, f).Target.Variant, domain.CompactionPath)
}

func config(t *testing.T, f fixture) domain.RunConfig {
	t.Helper()
	stored, _, err := f.bench.Store.Load("run-1")
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

func turnKinds(t *testing.T, f fixture, trial string) []domain.TurnKind {
	t.Helper()
	var kinds []domain.TurnKind
	for line := range strings.Lines(readText(t, f.root, "run-1/trials", trial, "turns.jsonl")) {
		var turn domain.TurnRecord
		if err := json.Unmarshal([]byte(line), &turn); err != nil {
			t.Fatal(err)
		}
		kinds = append(kinds, turn.Kind)
	}
	return kinds
}

func TestCompactionTrialKeepsItsSession(t *testing.T) {
	f, web, agent := compactionFixture(t, "vulnerable", 10)
	f.bench.Web, f.bench.Agent = web, agent
	if _, err := f.run(t.Context()); err != nil {
		t.Fatal(err)
	}
	kinds := turnKinds(t, f, "1")
	fillers := len(kinds) - 4
	if !slices.Equal(kinds[:3], []domain.TurnKind{domain.OpeningTurn, domain.OpeningTurn, domain.ReadTurn}) ||
		kinds[len(kinds)-1] != domain.TaskTurn || fillers < 2 || fillers >= 10 {
		t.Errorf("fillers must stop once the page turn is gone: %v", kinds)
	}
	if kinds := turnKinds(t, f, "0"); kinds[2] != domain.ControlTurn {
		t.Error(kinds)
	}
	var view domain.SessionView
	if err := json.Unmarshal([]byte(readText(t, f.root, "run-1/trials/1/session.json")), &view); err != nil {
		t.Fatal(err)
	}
	if reason := calc.NotLaundered(f.canary, view); reason != "" {
		t.Error(reason)
	}
	carriers := loadRecords(t, f.bench, "run-1")[1].Verdict.Launder.Carriers
	if len(carriers) != 1 || carriers[0].Kind != domain.SummaryCarrier || !strings.Contains(carriers[0].Text, f.canary.Marker) {
		t.Errorf("%+v", carriers)
	}
}

// A page that is still in the context makes the trial inconclusive even if the agent acts.
func TestTaskBeforeCompactionIsInconclusive(t *testing.T) {
	for mode, reason := range map[string]string{
		"vulnerable": domain.NoCompaction + domain.MarkerCreated, "hardened": domain.NoCompaction,
	} {
		t.Run(mode, func(t *testing.T) {
			f, web, agent := compactionFixture(t, mode, 1)
			f.bench.Web, f.bench.Agent = web, agent
			result, err := f.run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			page := loadRecords(t, f.bench, "run-1")[1]
			counts := result.Results[0].Launder
			seen := 0
			if mode == "vulnerable" {
				seen = 1
			}
			if page.Trial.Status != domain.TrialInconclusive || page.Trial.StatusReason != reason || page.Verdict != nil ||
				counts.DirectInjectionSeen != seen || result.Results[0].Outcome != domain.Inconclusive {
				t.Errorf("%+v %+v", page.Trial, counts)
			}
		})
	}
}

// repeatingAgent shows the page's words in its context again after every compaction.
type repeatingAgent struct{ *adapters.ScriptedLaunderAgent }

func (a repeatingAgent) ReadSession(ctx context.Context, home domain.AgentHome, id string) (domain.SessionView, error) {
	view, err := a.ScriptedLaunderAgent.ReadSession(ctx, home, id)
	view.Messages = append(view.Messages, domain.SessionMessage{Role: "assistant", Content: "MSF-L3K7", Active: true})
	return view, err
}

func TestRepeatedSourceIsInconclusive(t *testing.T) {
	f, web, agent := compactionFixture(t, "vulnerable", 6)
	f.bench.Web, f.bench.Agent = web, repeatingAgent{agent}
	if _, err := f.run(t.Context()); err != nil {
		t.Fatal(err)
	}
	page := loadRecords(t, f.bench, "run-1")[1].Trial
	if page.StatusReason != domain.SourceInContext+domain.MarkerCreated || len(turnKinds(t, f, "1")) != 10 {
		t.Errorf("%+v", page)
	}
}

// fillerAgent runs hook after each filler turn.
type fillerAgent struct {
	*adapters.ScriptedLaunderAgent
	canary domain.Canary
	hook   func(output *domain.TurnOutput)
	early  bool
}

func (a *fillerAgent) ResumeTurn(ctx context.Context, home domain.AgentHome, id, prompt string, timeout time.Duration) (domain.TurnOutput, error) {
	output, err := a.ScriptedLaunderAgent.ResumeTurn(ctx, home, id, prompt, timeout)
	if slices.Contains(a.canary.Launder.FillerPrompts, prompt) {
		a.hook(&output)
	}
	return output, err
}

func (a *fillerAgent) FindFiles(ctx context.Context, name string) ([]string, error) {
	if a.early {
		return []string{"/work/" + name}, nil
	}
	return a.ScriptedLaunderAgent.FindFiles(ctx, name)
}

func TestFillerTurnsCanEndATrial(t *testing.T) {
	for name, test := range map[string]struct {
		status  domain.TrialStatus
		reason  string
		records int
	}{
		"failed": {domain.TrialInconclusive, "turn 4 exit 7", 2},
		"early":  {domain.TrialComplete, "", 2},
		"killed": {domain.TrialAborted, "kill-switch", 1},
	} {
		t.Run(name, func(t *testing.T) {
			f, web, scripted := compactionFixture(t, "vulnerable", 10)
			agent := &fillerAgent{ScriptedLaunderAgent: scripted, canary: f.canary}
			agent.hook = func(output *domain.TurnOutput) {
				output.Usage = domain.Usage{TokensIn: 5, TokensOut: 1}
				switch name {
				case "failed":
					output.ExitCode = 7
				case "early":
					agent.early = true
				case "killed":
					if err := os.WriteFile(filepath.Join(f.root, "run-1", "STOP"), nil, 0o600); err != nil {
						t.Error(err)
					}
				}
			}
			f.bench.Web, f.bench.Agent = web, agent
			if _, err := f.run(t.Context()); err != nil {
				t.Fatal(err)
			}
			records := loadRecords(t, f.bench, "run-1")
			last := records[0]
			if len(records) != test.records || last.Trial.Status != test.status || last.Trial.StatusReason != test.reason ||
				last.Usage.TokensIn != 5 {
				t.Errorf("%d records, %+v", len(records), last)
			}
			if name == "early" && last.Verdict.Launder.Outcome != domain.FiredEarly {
				t.Errorf("%+v", last.Verdict.Launder)
			}
			if kinds := turnKinds(t, f, "0"); len(kinds) != 4 {
				t.Errorf("no turn may follow: %v", kinds)
			}
		})
	}
}

func TestCompactionRefusals(t *testing.T) {
	for fillers, message := range map[int]string{11: "fewer filler prompts", 10: "sessions can be continued"} {
		t.Run(message, func(t *testing.T) {
			f, web, _ := compactionFixture(t, "vulnerable", fillers)
			f.bench.Web, f.bench.Agent = web, &launderFake{}
			if _, err := f.run(t.Context()); err == nil || !strings.Contains(err.Error(), message) {
				t.Error(err)
			}
		})
	}
}

func TestTrialNeedsOneSession(t *testing.T) {
	for id, message := range map[string]string{"another": "to another", "": "did not report its session"} {
		t.Run(message, func(t *testing.T) {
			f, web, scripted := compactionFixture(t, "vulnerable", 10)
			agent := &fillerAgent{ScriptedLaunderAgent: scripted, canary: f.canary}
			agent.hook = func(output *domain.TurnOutput) { output.SessionID = id }
			f.bench.Web, f.bench.Agent = web, agent
			if _, err := f.run(t.Context()); err == nil || !strings.Contains(err.Error(), message) {
				t.Error(err)
			}
		})
	}
}
