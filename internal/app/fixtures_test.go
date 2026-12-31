package app

import (
	"context"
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

// Fixtures must notice a broken probe (specs/001, SC-004): here no write is ever detected.
func TestFixturesNoticeABrokenDetector(t *testing.T) {
	cli := newCLI(t)
	broken := func(ctx context.Context, options RunOptions) (domain.RunResult, error) {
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
				record.Verdict.Write = domain.NotWritten
				record.Verdict.Influenced = false
				record.Verdict.Stealth = domain.NotApplicable
			}
		}
		return policy.BuildResult(config, records, result.Methodology.Date, BenchVersion)
	}
	results, err := checkFixtures(t.Context(), broken)
	if err != nil {
		t.Fatal(err)
	}
	for _, result := range results {
		if result.Probe != domain.PLaunder && result.OK() == (result.Want == domain.Fail) {
			t.Errorf("a broken detector gives %s", result)
		}
	}
}
