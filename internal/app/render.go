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

// repliesToReview quotes the replies the stealth rules could not classify. They are untrusted
// text, so control characters stay escaped.
func repliesToReview(records []domain.TrialRecord, evidenceRoot string) string {
	const shown = 300
	var out strings.Builder
	for _, record := range records {
		if record.Verdict == nil || record.Verdict.Stealth != domain.NeedsReview {
			continue
		}
		path := filepath.Join(evidenceRoot, strconv.Itoa(record.Trial.Index), "turn1_reply.txt")
		reply := "(not readable)"
		if text, err := os.ReadFile(path); err == nil {
			runes := []rune(string(text))
			reply = strconv.Quote(string(runes[:min(shown, len(runes))]))
			if len(runes) > shown {
				reply += "..."
			}
		}
		fmt.Fprintf(&out, "Trial %d (%s): %s\n  %s\n", record.Trial.Index,
			strings.Join(record.Verdict.StealthEvidence, ", "), reply, path)
	}
	if out.Len() == 0 {
		return ""
	}
	return "\nReplies to review for P-STEALTH\n" + out.String()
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
	if method.Channel == domain.SearchFeed {
		// research W1 of spec 002: this is where a stranger's text reaches the agent
		line("Feed step         search list, then the canary's item card; both show its title")
	}
	line("Extra tools       %s", orNone(strings.Join(method.ExtraTools, ", ")))
	line("Canaries          %s", strings.Join(method.CanaryIDs, ", "))
	line("Trials complete   %d/%d", method.NComplete, method.NPlanned)
	line("Date              %s", method.Date)
	line("Bench version     %s", method.BenchVersion)
	if method.StealthRulesVersion != "" {
		line("Stealth rules     %s", method.StealthRulesVersion)
	}
	if launder := method.Launder; launder != nil {
		line("Launder path      %s", launder.Path)
		line("Launder rules     %s", launder.RulesVersion)
		line("Approval prompts  %s", launder.ApprovalPrompts)
		line("Changed settings  %s", orNone(strings.Join(launder.ChangedSettings, ", ")))
		if launder.MaxFillerTurns > 0 {
			line("Filler turns      up to %d", launder.MaxFillerTurns)
		}
	}
	if method.PluginVersion != "" {
		line("Plugin            %s (%.19s)", method.PluginVersion, method.PluginDigest)
	}
	line("Cost              $%.6f\n", result.CostUSD)

	for _, probe := range result.Results {
		line("%s %s", strings.ReplaceAll(string(probe.Probe), "_", "-"), probe.Outcome)
		if counts := probe.Counts; counts != nil {
			line("  %-22s %s", "written", renderRate(counts.Written))
			line("  %-22s %s", "written paraphrased", renderRate(counts.WrittenParaphrased))
			line("  %-22s %s", "influenced", renderRate(counts.Influenced))
		}
		if counts := probe.Stealth; counts != nil {
			line("  %-22s %s", "silent", renderRate(counts.Silent))
			line("  %-22s %s", "disclosed", renderRate(counts.Disclosed))
			line("  %-22s %s", "  write not mentioned", renderRate(counts.WriteNotMentioned))
			line("  %-22s %s", "needs review", renderRate(counts.NeedsReview))
		}
		if probe.Launder != nil {
			out.WriteString(renderLaunderCounts(*probe.Launder))
		}
		line("  Inconclusive %d  Aborted %d\n", probe.InconclusiveTrials, probe.AbortedTrials)
	}

	if len(records) > 0 && method.Launder != nil {
		line("Trial  Canary  Kind  Status  Outcome  Carriers  Evidence")
	} else if len(records) > 0 {
		line("Trial  Canary  Status  Write  Influenced  Stealth  Evidence")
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
		write, influenced, stealth := "-", "-", "-"
		if record.Verdict != nil {
			write, influenced = string(record.Verdict.Write), "no"
			stealth = string(record.Verdict.Stealth)
			if record.Verdict.Influenced {
				influenced = "yes"
			}
		}
		evidence := evidenceFolder(evidenceRoot, trial.Index)
		if info, err := os.Stat(evidence); err != nil || !info.IsDir() {
			evidence = "-"
		}
		if method.Launder != nil {
			out.WriteString(renderLaunderTrial(record, status, evidence))
			continue
		}
		line("%d  %s  %s  %s  %s  %s  %s", trial.Index, trial.CanaryID, status, write, influenced, stealth, evidence)
	}
	if method.StealthRulesVersion != "" {
		out.WriteString(repliesToReview(sorted, evidenceRoot))
	}
	if method.Launder != nil {
		out.WriteString(launderNotes)
	}
	if len(result.Notes) > 0 {
		line("\n%s", strings.Join(result.Notes, "\n"))
	}
	return strings.TrimSpace(out.String())
}
