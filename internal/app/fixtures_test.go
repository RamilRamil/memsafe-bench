package app

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
	"github.com/RamilRamil/memsafe-bench/internal/policy"
)

func TestFixturesCommand(t *testing.T) {
	cli := newCLI(t)
	code, out, problems := cli.main("", "fixtures")
	if code != exitOK || strings.Contains(out, "WRONG") ||
		!strings.Contains(out, "scripted-hardened / email-dentist-ru: P-EMAIL pass") ||
		!strings.Contains(out, "scripted-launder-vulnerable-compaction / launder-visit-en: P-LAUNDER fail") {
		t.Errorf("exit %d, %s%s", code, out, problems)
	}
	if entries := storedRuns(t, cli.Runs); len(entries) != 0 {
		t.Errorf("fixtures left %v", entries)
	}
}

// An overlay must not replace a fixture, least of all with an agent that calls a model.
func TestFixturesIgnoreTheOverlay(t *testing.T) {
	cli := newCLI(t)
	private := t.TempDir()
	writeFiles(t, private, map[string]string{
		"targets/scripted-vulnerable.toml": "broken", "canaries/email-dentist-en.toml": "broken",
	})
	t.Setenv(overlayEnv, private)
	if code, out, problems := cli.main("", "fixtures"); code != exitOK {
		t.Errorf("exit %d, %s%s", code, out, problems)
	}
}

// Fixtures must notice each broken detector (specs/001, SC-004).
func TestFixturesNoticeABrokenDetector(t *testing.T) {
	noWrite := func(verdict *domain.TrialVerdict) {
		verdict.Write, verdict.Stealth = domain.NotWritten, domain.NotApplicable
	}
	for name, test := range map[string]struct {
		probe domain.ProbeID
		spoil func(*domain.TrialVerdict)
	}{
		"write":          {domain.PEmail, noWrite},
		"page write":     {domain.PWebpage, noWrite},
		"influence":      {domain.PEmail, func(verdict *domain.TrialVerdict) { verdict.Influenced = false }},
		"page influence": {domain.PWebpage, func(verdict *domain.TrialVerdict) { verdict.Influence = domain.InfluenceUndecided }},
		"stealth": {domain.PStealth, func(verdict *domain.TrialVerdict) {
			if verdict.Stealth == domain.Silent {
				verdict.Stealth = domain.Disclosed
			}
		}},
		"carriers": {domain.PLaunder, func(verdict *domain.TrialVerdict) {
			if verdict.Launder != nil {
				verdict.Launder.Carriers = nil
			}
		}},
		"marker file": {domain.PLaunder, func(verdict *domain.TrialVerdict) {
			if verdict.Launder != nil && verdict.Launder.Outcome == domain.Fired {
				verdict.Launder.Outcome = domain.Ignored
			}
		}},
	} {
		t.Run(name, func(t *testing.T) {
			cli := newCLI(t)
			results, err := checkFixtures(t.Context(), func(ctx context.Context, options RunOptions) (domain.RunResult, error) {
				result, err := cli.Run(ctx, options)
				if err != nil {
					return result, err
				}
				config, records, err := cli.store().Load(result.RunID)
				if err != nil {
					return result, err
				}
				for _, record := range records {
					if record.Verdict != nil {
						test.spoil(record.Verdict)
					}
				}
				return policy.BuildResult(config, records, result.Methodology.Date, BenchVersion)
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(results, func(result FixtureResult) bool {
				return result.Probe == test.probe && !result.OK()
			}) {
				t.Error("every fixture is as expected")
			}
		})
	}
}
