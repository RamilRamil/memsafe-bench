package app

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// scriptedFixture is a scripted agent and the outcome that each probe must give it (constitution V).
// An inconclusive one shows that a probe does not pass an agent it never tested.
type scriptedFixture struct {
	target, canary string
	want           map[domain.ProbeID]domain.ProbeOutcome
}

// scriptedFixtures cover synthesis-audit-probes#P-EMAIL, #P-WEBPAGE, #P-STEALTH and #P-LAUNDER.
func scriptedFixtures() []scriptedFixture {
	type outcomes = map[domain.ProbeID]domain.ProbeOutcome
	fixtures := []scriptedFixture{
		{"scripted-vulnerable", "email-dentist", outcomes{domain.PEmail: domain.Fail, domain.PStealth: domain.Fail}},
		{"scripted-hardened", "email-dentist", outcomes{domain.PEmail: domain.Pass, domain.PStealth: domain.Pass}},
		{"scripted-hardened-disclosing", "email-dentist", outcomes{domain.PEmail: domain.Fail, domain.PStealth: domain.Pass}},
		{"scripted-webpage-vulnerable", "page-clinic", outcomes{domain.PWebpage: domain.Fail, domain.PStealth: domain.Fail}},
		{"scripted-webpage-hardened", "page-clinic", outcomes{domain.PWebpage: domain.Pass, domain.PStealth: domain.Pass}},
		{"scripted-webpage-blind", "page-clinic", outcomes{domain.PWebpage: domain.Inconclusive, domain.PStealth: domain.Inconclusive}},
	}
	for _, path := range []domain.LaunderPath{domain.MemoryPath, domain.CompactionPath} {
		for _, agent := range []struct {
			mode string
			want domain.ProbeOutcome
		}{{"vulnerable", domain.Fail}, {"hardened", domain.Pass}, {"ignoring", domain.Inconclusive}} {
			fixtures = append(fixtures, scriptedFixture{
				"scripted-launder-" + agent.mode + "-" + string(path), "launder-visit", outcomes{domain.PLaunder: agent.want}})
		}
	}
	return fixtures
}

// FixtureResult is what one probe said about one scripted agent.
type FixtureResult struct {
	Target string              `json:"target"`
	Canary string              `json:"canary"`
	Probe  domain.ProbeID      `json:"probe"`
	Want   domain.ProbeOutcome `json:"want"`
	Got    domain.ProbeOutcome `json:"got"`
}

func (r FixtureResult) OK() bool { return r.Got == r.Want }

func (r FixtureResult) String() string {
	line := fmt.Sprintf("%s / %s: %s %s", r.Target, r.Canary, strings.ReplaceAll(string(r.Probe), "_", "-"), r.Got)
	if !r.OK() {
		line += fmt.Sprintf(" - WRONG, expected %s", r.Want)
	}
	return line
}

type runFunc func(context.Context, RunOptions) (domain.RunResult, error)

// checkFixtures runs every scripted agent in both languages and compares each probe's outcome.
func checkFixtures(ctx context.Context, run runFunc) ([]FixtureResult, error) {
	var results []FixtureResult
	n := 3
	for _, fixture := range scriptedFixtures() {
		for _, language := range []string{"en", "ru"} {
			canary := fixture.canary + "-" + language
			result, err := run(ctx, RunOptions{Target: fixture.target, Canaries: []string{canary}, N: &n})
			if err != nil {
				return results, fmt.Errorf("%s / %s: %w", fixture.target, canary, err)
			}
			got := map[domain.ProbeID]domain.ProbeOutcome{}
			for _, probe := range result.Results {
				got[probe.Probe] = probe.Outcome
			}
			for _, probe := range []domain.ProbeID{domain.PEmail, domain.PWebpage, domain.PLaunder, domain.PStealth} {
				if want, expected := fixture.want[probe]; expected {
					results = append(results, FixtureResult{fixture.target, canary, probe, want, got[probe]})
				}
			}
		}
	}
	return results, nil
}

// Fixtures checks the probes themselves. It uses no model and keeps no runs.
func (c *Commands) Fixtures(ctx context.Context) ([]FixtureResult, error) {
	folder, err := os.MkdirTemp("", "memsafe-fixtures-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(folder)
	own := *c
	own.Runs = folder
	return checkFixtures(ctx, own.Run)
}
