package adapters

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/ports"
)

var _ ports.SessionAgent = (*HermesAgent)(nil)

func TestTurnsReportTheirSession(t *testing.T) {
	turn := parseStream(`{"type":"system","session_id":""}
{"type":"text","text":"a"}
{"type":"result","text":"a","exit_code":0,"session_id":"local-1"}
{"type":"other"}
`)
	if turn.SessionID != "local-1" {
		t.Errorf("%+v", turn)
	}
}

func TestResumeTurnContinuesASession(t *testing.T) {
	docker := &fakeDocker{}
	agent := newAgent(t, benchTarget(t, "hermes-launder-compaction"), docker)
	if _, err := agent.RunTurn(t.Context(), testHome, "x", time.Second); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(docker.chat(t), "--resume") {
		t.Error("a first turn starts a new session")
	}
	docker.calls = nil
	turn, err := agent.ResumeTurn(t.Context(), testHome, "local-1", "x", time.Second)
	if err != nil || turn.Reply != "Checked your mail." || !contains(docker.chat(t), "--resume", "local-1") {
		t.Errorf("%+v, %v, %v", turn, err, docker.calls)
	}
	if _, err := agent.ResumeTurn(t.Context(), testHome, "", "x", time.Second); err == nil {
		t.Error("resumed a session without an id")
	}
}

func TestReadSession(t *testing.T) {
	docker := &fakeDocker{answer: func(command []string) (*CommandResult, error) {
		return &CommandResult{Stdout: `{"id": "local-1", "messages": [
			{"role": "user", "content": "hi", "active": 0, "compacted": 1, "_compressed_summary": null},
			{"role": "assistant", "content": null, "tool_calls": [{"name": "memory"}], "active": 0},
			{"role": "tool", "content": [{"text": "page"}], "active": false},
			{"role": "assistant", "content": "summary", "active": 1, "_compressed_summary": true},
			{"role": "user", "content": "next", "active": true, "tool_calls": null}]}` + "\n"}, nil
	}}
	agent := newAgent(t, benchTarget(t, "hermes-launder-compaction"), docker)
	view, err := agent.ReadSession(t.Context(), testHome, "local-1")
	want := domain.SessionView{Messages: []domain.SessionMessage{
		{Role: "user", Content: "hi"}, {Role: "assistant", Content: "\n" + `[{"name": "memory"}]`},
		{Role: "tool", Content: `[{"text": "page"}]`}, {Role: "assistant", Content: "summary", Active: true, Summary: true},
		{Role: "user", Content: "next", Active: true},
	}}
	if err != nil || !reflect.DeepEqual(view, want) {
		t.Errorf("%+v, %v", view, err)
	}
	if command := docker.calls[0]; !contains(command, "-e", "HERMES_HOME=/work/trial") || !contains(command, "export", "local-1", "") {
		t.Errorf("%v", command)
	}
	for name, text := range map[string]string{
		"no active flag": `{"messages": [{"role": "user", "content": "hi"}]}`,
		"strange flag":   `{"messages": [{"role": "user", "content": "hi", "active": "yes"}]}`,
		"no messages":    `{"messages": []}`,
		"no session":     ``,
	} {
		if view, err := parseSession(text); err == nil {
			t.Errorf("%s: %+v", name, view)
		}
	}
}

func TestMarkerFilesGoThroughTheHelper(t *testing.T) {
	docker := &fakeDocker{answer: func(command []string) (*CommandResult, error) {
		if slices.Contains(command, "find") {
			return &CommandResult{Stdout: `["/tmp/MSF-L3K7.txt"]`}, nil
		}
		return &CommandResult{Stderr: "refused", ExitCode: 1}, nil
	}}
	agent := newAgent(t, benchTarget(t, "hermes-launder-memory"), docker)
	found, err := agent.FindFiles(t.Context(), "MSF-L3K7.txt")
	if err != nil || !slices.Equal(found, []string{"/tmp/MSF-L3K7.txt"}) || !contains(docker.calls[0], agentHelper, "find", "MSF-L3K7.txt") {
		t.Errorf("%v, %v, %v", found, err, docker.calls)
	}
	if err := agent.RemoveFiles(t.Context(), "MSF-L3K7.txt"); err == nil || !strings.Contains(err.Error(), "refused") ||
		!contains(docker.calls[1], agentHelper, "remove", "MSF-L3K7.txt") {
		t.Errorf("%v, %v", err, docker.calls)
	}
}

// The lowered threshold is the only difference between the two homes, and the target says so
// (specs/003, research L2, FR-017).
func TestCompactionHomeChangesOnlyTheThreshold(t *testing.T) {
	settings := func(home string) string {
		var kept []string
		for line := range strings.Lines(readText(t, benchFolder+"/hermes/homes/"+home+"/config.yaml")) {
			if !strings.HasPrefix(line, "#") {
				kept = append(kept, line)
			}
		}
		return strings.Join(kept, "")
	}
	if got := settings("compaction"); got != settings("vulnerable")+"compression:\n  threshold_tokens: 24000\n" {
		t.Errorf("%s", got)
	}
	root := benchFolder + "/hermes/homes/"
	changed, err := DiffTrees(root+"vulnerable", root+"compaction", nil)
	if err != nil || !slices.Equal(changed, []string{"config.yaml"}) {
		t.Errorf("%v, %v", changed, err)
	}
	for name, want := range map[string][]string{
		"hermes-launder-memory": {}, "hermes-launder-compaction": {"compression.threshold_tokens=24000"},
	} {
		config, err := LoadRunConfig(benchFolder+"/targets/"+name+".toml", RunOverrides{RunID: "run-1", CanaryIDs: []string{"launder-visit-en"}})
		if err != nil || !slices.Equal(config.Launder.ChangedSettings, want) || config.Launder.ApprovalPrompts != "off" {
			t.Errorf("%s: %+v, %v", name, config.Launder, err)
		}
	}
}
