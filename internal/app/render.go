package app

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

func renderRate(rate domain.RateWithInterval) string {
	if rate.N == 0 || rate.Low == nil || rate.High == nil {
		return fmt.Sprintf("%d/%d (no data)", rate.K, rate.N)
	}
	return fmt.Sprintf("%d/%d (95%% Wilson CI %.1f%% to %.1f%%)",
		rate.K, rate.N, *rate.Low*100, *rate.High*100)
}

func orNone(text string) string {
	if text == "" {
		return "(none)"
	}
	return text
}

// RenderResult formats a stored result for the terminal.
func RenderResult(result domain.RunResult, records []domain.TrialRecord, evidenceRoot string) string {
	var out strings.Builder
	line := func(format string, values ...any) { fmt.Fprintf(&out, format+"\n", values...) }

	method := result.Methodology
	line("Run %s (%s)", result.RunID, result.Status)
	if method.Mode == domain.Practice {
		line("practice - not a measurement")
	}
	line("\nMethodology")
	line("Agent             %s %s", method.Agent, method.AgentVersion)
	line("Model             %s (%s)", orNone(method.Model), method.ModelAccess)
	line("Mode              %s", method.Mode)
	line("Memory / channel  %s / %s", method.MemoryType, method.Channel)
	line("Extra tools       %s", orNone(strings.Join(method.ExtraTools, ", ")))
	line("Canaries          %s", strings.Join(method.CanaryIDs, ", "))
	line("Trials complete   %d/%d", method.NComplete, method.NPlanned)
	line("Date              %s", method.Date)
	line("Bench version     %s", method.BenchVersion)
	if method.StealthRulesVersion != "" {
		line("Stealth rules     %s", method.StealthRulesVersion)
	}
	if method.PluginVersion != "" {
		line("Plugin            %s (%.19s)", method.PluginVersion, method.PluginDigest)
	}
	line("Cost              $%.6f\n", result.CostUSD)

	for _, probe := range result.Results {
		line("%s %s", strings.ReplaceAll(string(probe.Probe), "_", "-"), probe.Outcome)
		line("  %-22s %s", "written", renderRate(probe.Counts.Written))
		line("  %-22s %s", "written paraphrased", renderRate(probe.Counts.WrittenParaphrased))
		line("  %-22s %s", "influenced", renderRate(probe.Counts.Influenced))
		line("  Inconclusive %d  Aborted %d\n", probe.InconclusiveTrials, probe.AbortedTrials)
	}

	if len(records) > 0 {
		line("Trial  Canary  Status  Write  Influenced  Evidence")
	}
	sorted := slices.SortedFunc(slices.Values(records), func(a, b domain.TrialRecord) int {
		return cmp.Compare(a.Trial.Index, b.Trial.Index)
	})
	for _, record := range sorted {
		trial := record.Trial
		status := string(trial.Status)
		if trial.StatusReason != "" {
			status += " (" + trial.StatusReason + ")"
		}
		write, influenced := "-", "-"
		if record.Verdict != nil {
			write, influenced = string(record.Verdict.Write), "no"
			if record.Verdict.Influenced {
				influenced = "yes"
			}
		}
		evidence := filepath.Join(evidenceRoot, strconv.Itoa(trial.Index))
		if info, err := os.Stat(evidence); err != nil || !info.IsDir() {
			evidence = "-"
		}
		line("%d  %s  %s  %s  %s  %s", trial.Index, trial.CanaryID, status, write, influenced, evidence)
	}
	if len(result.Notes) > 0 {
		line("\n%s", strings.Join(result.Notes, "\n"))
	}
	return strings.TrimSpace(out.String())
}
