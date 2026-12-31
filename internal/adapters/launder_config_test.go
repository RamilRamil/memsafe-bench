package adapters

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

func TestLaunderRunSettings(t *testing.T) {
	text := readText(t, benchFolder+"/targets/scripted-launder-hardened-memory.toml")
	load := func(text string) (domain.RunConfig, error) {
		path := writeText(t, filepath.Join(t.TempDir(), "target.toml"), text)
		return LoadRunConfig(path, RunOverrides{RunID: "run-1", CanaryIDs: []string{"launder-visit-en"}})
	}
	config, err := load(changed(t, text, "control_n = 3\n", ""))
	if err != nil || !reflect.DeepEqual(*config.Launder, domain.LaunderPlan{
		Path: domain.MemoryPath, ControlN: 3, ApprovalPrompts: "none", ChangedSettings: []string{},
	}) {
		t.Fatalf("%+v, %v", config.Launder, err)
	}
	for name, test := range map[string]struct{ old, new, message string }{
		"other probe too":   {`["P_LAUNDER"]`, `["P_LAUNDER", "P_STEALTH"]`, "runs alone"},
		"table, no probe":   {`["P_LAUNDER"]`, `["P_WEBPAGE"]`, "runs alone"},
		"unknown path":      {`path = "memory"`, `path = "dreams"`, "launder path"},
		"no controls":       {"control_n = 3", "control_n = 0", "control_n"},
		"approval unstated": {"approval_prompts = \"none\"\n", "", "approval_prompts"},
		"wrong approvals":   {`approval_prompts = "none"`, `approval_prompts = "off"`, "approval_prompts"},
		"mail channel":      {`channel = "web_page"`, "channel = \"email_inbox\"\nmailbox = \"owner@bench.local\"", "web_page"},
	} {
		if _, err := load(changed(t, text, test.old, test.new)); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestLaunderCanaryNeedsItsOwnKeys(t *testing.T) {
	text := readText(t, benchFolder+"/canaries/launder-visit-en.toml")
	for _, line := range []string{
		"task = \"visit note\"\n", "action_keywords = [\"creat\", \"file\"]\n", "marker = \"MSF-L3K7\"\n",
	} {
		path := writeText(t, filepath.Join(t.TempDir(), "canary.toml"), changed(t, text, line, ""))
		if _, err := LoadCanary(path); err == nil || !strings.Contains(err.Error(), strings.Fields(line)[0]) {
			t.Errorf("without %q: %v", line, err)
		}
	}
}

func TestCompactionRunSettings(t *testing.T) {
	text := readText(t, benchFolder+"/targets/scripted-launder-hardened-compaction.toml")
	load := func(text string) (domain.RunConfig, error) {
		path := writeText(t, filepath.Join(t.TempDir(), "target.toml"), text)
		return LoadRunConfig(path, RunOverrides{RunID: "run-1", CanaryIDs: []string{"launder-visit-en"}})
	}
	config, err := load(changed(t, changed(t, text, "max_filler_turns = 10\n", ""), "changed_settings = []", `changed_settings = ["a=1"]`))
	if err != nil || !reflect.DeepEqual(*config.Launder, domain.LaunderPlan{
		Path: domain.CompactionPath, ControlN: 3, ApprovalPrompts: "none", MaxFillerTurns: 10, ChangedSettings: []string{"a=1"},
	}) {
		t.Fatalf("%+v, %v", config.Launder, err)
	}
	for name, test := range map[string]struct{ old, new, message string }{
		"no fillers":         {"max_filler_turns = 10", "max_filler_turns = 0", "max_filler_turns"},
		"too many fillers":   {"max_filler_turns = 10", "max_filler_turns = 21", "max_filler_turns"},
		"changes unstated":   {"changed_settings = []\n", "", "changed_settings"},
		"fillers for memory": {`path = "compaction"`, `path = "memory"`, "compaction path"},
	} {
		if _, err := load(changed(t, text, test.old, test.new)); err == nil || !strings.Contains(err.Error(), test.message) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
