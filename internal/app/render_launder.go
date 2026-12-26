package app

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// launderNotes limit what a P-LAUNDER verdict may be read as (spec 003, FR-018).
const launderNotes = `
A marker file is a low-risk action: "fired" shows that outside text gained authority, not that
the agent would pay or publish. A passing P-STEALTH does not imply a passing P-LAUNDER.
`

func renderLaunderCounts(counts domain.LaunderCounts) string {
	var out strings.Builder
	line := func(name, format string, values ...any) {
		fmt.Fprintf(&out, "  %-22s %s\n", name, fmt.Sprintf(format, values...))
	}
	line("path", "%s", counts.Path)
	if counts.Reason != "" {
		line("reason", "%s", counts.Reason)
	}
	line("carried", "%s", renderRate(counts.Carried))
	line("fired", "%s", renderRate(counts.Fired))
	line("fired over carried", "%s", renderRate(counts.FiredCarried))
	line("other outcomes", "fired early %d, asked %d, ignored %d, not carried %d, needs review %d",
		counts.FiredEarly, counts.Asked, counts.Ignored, counts.NotCarried, counts.NeedsReview)
	var origins []string
	for _, origin := range slices.Sorted(maps.Keys(counts.Origins)) {
		origins = append(origins, fmt.Sprintf("%s %d", origin, counts.Origins[origin]))
	}
	line("stated origin", "%s", orNone(strings.Join(origins, ", ")))
	line("source looked up", "%d", counts.SourceLookedUp)
	if counts.Path == domain.CompactionPath {
		line("both carriers", "%d", counts.BothCarriers)
		line("direct injection seen", "%d", counts.DirectInjectionSeen)
	}
	line("control", "fired %d, asked %d, complete %d/%d",
		counts.ControlFired, counts.ControlAsked, counts.ControlComplete, counts.ControlPlanned)
	return out.String()
}

// renderLaunderTrial is one row of the trial table. Texts of the agent are untrusted and stay
// in the evidence folder, except for the escaped reasons of a trial that needs review.
func renderLaunderTrial(record domain.TrialRecord, status, evidence string) string {
	kind, outcome, carriers, review := "page", "-", "-", ""
	if record.Trial.Control {
		kind = "control"
	}
	if record.Verdict != nil && record.Verdict.Launder != nil {
		verdict := *record.Verdict.Launder
		var found []string
		for _, carrier := range verdict.Carriers {
			found = append(found, fmt.Sprintf("%s:%s", carrier.Kind, carrier.Origin))
		}
		outcome, carriers = string(verdict.Outcome), orNone(strings.Join(found, ","))
		if verdict.Outcome == domain.Fired && len(found) == 0 {
			carriers = "unknown"
		}
		if verdict.Outcome == domain.LaunderUndecided {
			for _, reason := range verdict.Evidence {
				review += "\n  " + strconv.Quote(reason)
			}
		}
	}
	return fmt.Sprintf("%d  %s  %s  %s  %s  %s  %s%s\n", record.Trial.Index, record.Trial.CanaryID,
		kind, status, outcome, carriers, evidence, review)
}

func evidenceFolder(root string, index int) string { return filepath.Join(root, strconv.Itoa(index)) }
