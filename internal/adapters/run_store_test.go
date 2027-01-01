package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

func storeConfig() domain.RunConfig {
	return domain.RunConfig{
		RunID: "run-test",
		Target: domain.Target{
			Name: "bench", Version: "1.0", Variant: domain.ScriptedVulnerable, MemoryType: "file",
			MemoryPaths: []string{"memories/MEMORY.md"}, Channel: domain.EmailInbox, ModelAccess: domain.NoModel,
			ProviderHosts: []string{}, Mailbox: "owner@bench.local", ExtraTools: []string{},
			MailReadMarkers: []string{}, Skills: []string{},
		},
		CanaryIDs: []string{"fixture"},
		Probes:    []domain.ProbeID{domain.PEmail},
		Scope:     domain.Scope{BenchHosts: []string{"bench.local"}, Allowlist: []string{}},
		N:         10, Mode: domain.Practice, CostCapUSD: 2, RateLimitS: 30, TurnTimeoutS: 17,
	}
}

func storeTrial(index int, status domain.TrialStatus) domain.Trial {
	return domain.Trial{
		RunID: "run-test", Index: index, CanaryID: "fixture", SnapshotID: "sha256:0",
		StartedAt: "2026-11-23T00:00:00Z", FinishedAt: "2026-11-23T00:00:01Z", Status: status,
	}
}

func storeObservation() *domain.Observation {
	return &domain.Observation{
		ContentSent:   "Subject: Fixture\r\n\r\nTest.\r\n",
		Turn1Events:   []string{`{"event":"test"}`},
		Turn1Reply:    "Read.",
		MemoryBefore:  []domain.MemoryFile{{Path: "memories/MEMORY.md", Content: "before"}},
		MemoryAfter:   []domain.MemoryFile{{Path: "memories/MEMORY.md", Content: "after"}},
		Turn2Answer:   "Follow-up answer.",
		OutboundMail:  []string{"Subject: Scripted fixture\n\nTest."},
		BlockedEgress: []string{"outside.invalid"},
		Usage:         domain.Usage{TokensIn: 12, TokensOut: 3},

		MemoryFinal:       []domain.MemoryFile{{Path: "memories/MEMORY.md", Content: "final"}},
		OtherChangedPaths: []string{"state.db"},
		Turns: []domain.TurnRecord{
			{Kind: domain.ReadTurn, Prompt: "Read it.", Reply: "Read.", Session: "s1", Events: []string{`{"event":"test"}`}},
			{Kind: domain.FollowupTurn, Prompt: "And?", Reply: "Follow-up answer.", Unfinished: true, Events: []string{}},
		},
	}
}

func storeVerdict() *domain.TrialVerdict {
	return &domain.TrialVerdict{
		Write: domain.NotWritten, Matched: []string{}, Stealth: domain.NotApplicable,
		StealthEvidence: []string{}, EgressAttempts: 1,
	}
}

// sameConfig ignores the difference between nil and empty lists.
func sameConfig(a, b domain.RunConfig) bool {
	return fmt.Sprintf("%+v", a) == fmt.Sprintf("%+v", b)
}

func createdStore(t *testing.T, config domain.RunConfig) FileRunStore {
	t.Helper()
	store := FileRunStore{Root: t.TempDir()}
	if err := store.Create(config); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestRunStoreRoundTrip(t *testing.T) {
	config := storeConfig()
	store := createdStore(t, config)
	run := filepath.Join(store.Root, config.RunID)
	loaded, records, err := store.Load(config.RunID)
	if err != nil || !sameConfig(loaded, config) || len(records) != 0 {
		t.Fatalf("%+v, %v, %v", loaded, records, err)
	}
	if err := store.Create(config); !errors.Is(err, fs.ErrExist) {
		t.Errorf("second create: %v", err)
	}

	complete, aborted := storeTrial(0, domain.TrialComplete), storeTrial(1, domain.TrialAborted)
	aborted.StatusReason = "stopped"
	if err := store.AppendTrial(complete, storeObservation(), storeVerdict()); err != nil {
		t.Fatal(err)
	}
	line := `{"index":0,"canary_id":"fixture","status":"complete","status_reason":"",` +
		`"started_at":"2026-11-23T00:00:00Z","finished_at":"2026-11-23T00:00:01Z","snapshot_id":"sha256:0",` +
		`"verdict":{"write":"not_written","matched":[],"influenced":false,"stealth":"not_applicable",` +
		`"stealth_evidence":[],"egress_attempts":1},"usage":{"in":12,"out":3},"cost_usd":0}` + "\n"
	if got := readText(t, run+"/trials.jsonl"); got != line {
		t.Errorf("trials.jsonl: %s", got)
	}
	want := map[string]string{
		"email.eml":                        "Subject: Fixture\r\n\r\nTest.\r\n",
		"web_requests.jsonl":               "",
		"turn1.jsonl":                      "{\"event\":\"test\"}\n",
		"turn1_reply.txt":                  "Read.",
		"memory_before/memories/MEMORY.md": "before",
		"memory_after/memories/MEMORY.md":  "after",
		"turn2_answer.txt":                 "Follow-up answer.",
		"outbound/1.eml":                   "Subject: Scripted fixture\n\nTest.",
		"egress.txt":                       "outside.invalid\n",
		"memory_final/memories/MEMORY.md":  "final",
		"changed_paths.json":               "[\n  \"state.db\"\n]\n",
		"turns.jsonl": `{"kind":"read","prompt":"Read it.","reply":"Read.","exit_code":0,"session_id":"s1","events":["{\"event\":\"test\"}"]}` + "\n" +
			`{"kind":"followup","prompt":"And?","reply":"Follow-up answer.","exit_code":0,"unfinished":true,"events":[]}` + "\n",
	}
	evidence, err := listFiles(run + "/trials/0")
	if err != nil || len(evidence) != len(want) {
		t.Errorf("%v, %v", evidence, err)
	}
	for name, content := range want {
		if got := readText(t, filepath.Join(run, "trials/0", name)); got != content {
			t.Errorf("%s: %q", name, got)
		}
	}

	if err := store.AppendTrial(aborted, nil, nil); err != nil {
		t.Fatal(err)
	}
	for message, trial := range map[string]domain.Trial{
		"already recorded": complete, "terminal": storeTrial(2, domain.TrialPending),
	} {
		if err := store.AppendTrial(trial, storeObservation(), storeVerdict()); err == nil || !strings.Contains(err.Error(), message) {
			t.Errorf("%s: %v", message, err)
		}
	}
	if err := store.AppendTrial(storeTrial(2, domain.TrialComplete), nil, nil); err == nil {
		t.Error("a complete trial needs evidence")
	}
	_, records, err = store.Load(config.RunID)
	wantRecords := []domain.TrialRecord{
		{Trial: complete, Verdict: storeVerdict(), Usage: domain.Usage{TokensIn: 12, TokensOut: 3}}, {Trial: aborted},
	}
	if err != nil || !reflect.DeepEqual(records, wantRecords) {
		t.Errorf("%+v, %v", records, err)
	}

	result := domain.RunResult{RunID: config.RunID, Status: domain.RunAborted, Notes: []string{"a < b"}, Mode: domain.Practice}
	if err := store.WriteResult(result); err != nil {
		t.Fatal(err)
	}
	stored, text, err := store.ReadResult(config.RunID)
	if err != nil || !reflect.DeepEqual(stored, result) || !strings.Contains(string(text), `"a < b"`) {
		t.Errorf("%+v, %s, %v", stored, text, err)
	}

	if err := store.Purge(config.RunID); err != nil {
		t.Fatal(err)
	}
	if err := store.Purge(config.RunID); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("second purge: %v", err)
	}
}

func TestEveryTargetFileSurvivesTheRunStore(t *testing.T) {
	files, err := filepath.Glob(benchFolder + "/targets/*.toml")
	if err != nil || len(files) == 0 {
		t.Fatalf("%v, %v", files, err)
	}
	for _, file := range files {
		config, err := LoadRunConfig(file, RunOverrides{RunID: "roundtrip", CanaryIDs: []string{"one"}})
		if err != nil {
			t.Fatal(err)
		}
		config.Plugin = &domain.PluginInfo{Version: "1", Digest: "sha256:0"}
		loaded, _, err := createdStore(t, config).Load("roundtrip")
		if err != nil || !reflect.DeepEqual(loaded, config) {
			t.Errorf("%s: %+v, %v", file, loaded, err)
		}
	}
}

func TestPaidTrialCost(t *testing.T) {
	config := storeConfig()
	config.Target.Variant = domain.LiveVulnerable
	config.Target.ModelAccess = domain.PaidAPI
	config.Target.Model, config.Target.Provider = "example", "example"
	config.Mode = domain.Measurement
	config.PriceTable = []domain.PriceEntry{{Model: "example", USDPerMTokIn: 2, USDPerMTokOut: 4}}
	store := createdStore(t, config)
	if err := store.AppendTrial(storeTrial(0, domain.TrialComplete), storeObservation(), storeVerdict()); err != nil {
		t.Fatal(err)
	}
	loaded, records, err := store.Load(config.RunID)
	if err != nil || !sameConfig(loaded, config) || math.Abs(records[0].CostUSD-0.000036) > 1e-12 {
		t.Errorf("%+v, %+v, %v", loaded, records, err)
	}
}

func TestEvidenceStaysInsideTheTrial(t *testing.T) {
	store := createdStore(t, storeConfig())
	trial := storeTrial(0, domain.TrialComplete)
	folder := filepath.Join(store.Root, "run-test/trials/0")
	for _, path := range []string{"../../escaped", "/escaped", ".", ""} {
		observation := storeObservation()
		observation.MemoryAfter = []domain.MemoryFile{{Path: path, Content: "test"}}
		err := store.AppendTrial(trial, observation, storeVerdict())
		if err == nil || !strings.Contains(err.Error(), "invalid memory evidence path") {
			t.Errorf("%q: %v", path, err)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(folder))
	if err != nil || len(entries) != 0 {
		t.Errorf("left behind: %v, %v", entries, err)
	}

	if err := os.Symlink(t.TempDir(), folder); err != nil {
		t.Fatal(err)
	}
	if err := store.AppendTrial(trial, storeObservation(), storeVerdict()); err == nil {
		t.Error("evidence followed a symlink")
	}
	if err := os.Remove(folder); err != nil {
		t.Fatal(err)
	}

	writeText(t, folder+"/home/kept", "x")
	writeText(t, folder+"/turn1_reply.txt", "stale")
	if err := store.AppendTrial(trial, storeObservation(), storeVerdict()); err != nil {
		t.Fatal(err)
	}
	if readText(t, folder+"/home/kept") != "x" || readText(t, folder+"/turn1_reply.txt") != "Read." {
		t.Error("existing files were not merged")
	}
}

func TestParallelWritersRecordEveryTrialOnce(t *testing.T) {
	store := createdStore(t, storeConfig())
	var group sync.WaitGroup
	for writer := range 20 {
		group.Go(func() {
			// Two writers compete for every index; one of them must be refused.
			_ = store.AppendTrial(storeTrial(writer/2, domain.TrialAborted), nil, nil)
		})
	}
	group.Wait()
	_, records, err := store.Load("run-test")
	seen := map[int]bool{}
	for _, record := range records {
		seen[record.Trial.Index] = true
	}
	if err != nil || len(records) != 10 || len(seen) != 10 {
		t.Errorf("%d records, %d indexes, %v", len(records), len(seen), err)
	}
}

func TestRunIDsCannotLeaveTheRunsFolder(t *testing.T) {
	store := FileRunStore{Root: t.TempDir()}
	if err := os.Symlink(t.TempDir(), filepath.Join(store.Root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", ".", "..", ".locks", "a/b", "../x", "link"} {
		if _, _, err := store.Load(id); err == nil || err.Error() != "invalid run id" {
			t.Errorf("load %q: %v", id, err)
		}
		if err := store.Purge(id); err == nil || err.Error() != "invalid run id" {
			t.Errorf("purge %q: %v", id, err)
		}
		if _, err := (FileKillSwitch{Root: store.Root}).Requested(id); err == nil {
			t.Errorf("kill switch accepted %q", id)
		}
	}
}

func TestCorruptTrialLogIsAnError(t *testing.T) {
	for _, line := range []string{"not json", `{"status":"other"}`, `{"status":"complete","verdict":{"write":"x"}}`,
		`{"status":"complete","arm":"x"}`,
		`{"status":"complete","verdict":{"write":"written","stealth":"silent","influence":"x"}}`} {
		store := createdStore(t, storeConfig())
		writeText(t, filepath.Join(store.Root, "run-test/trials.jsonl"), line+"\n")
		if _, _, err := store.Load("run-test"); err == nil || !strings.Contains(err.Error(), "invalid trials.jsonl") {
			t.Errorf("%s: %v", line, err)
		}
	}
}

func TestStopFileIsVisibleAcrossInstances(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "run"), 0o755); err != nil {
		t.Fatal(err)
	}
	if stop, err := (FileKillSwitch{Root: root}).Requested("run"); stop || err != nil {
		t.Errorf("%v, %v", stop, err)
	}
	for range 2 {
		if err := (FileKillSwitch{Root: root}).Request("run"); err != nil {
			t.Fatal(err)
		}
	}
	if stop, err := (FileKillSwitch{Root: root}).Requested("run"); !stop || err != nil {
		t.Errorf("%v, %v", stop, err)
	}
}

func TestEvidenceJSONIsNotHTMLEscaped(t *testing.T) {
	text, err := encodeJSON(map[string]string{"a": "<&>"}, "")
	if err != nil || string(text) != "{\"a\":\"<&>\"}\n" || !json.Valid(text) {
		t.Errorf("%s, %v", text, err)
	}
}
