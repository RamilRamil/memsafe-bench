package domain

// LaunderPath is where a retelling lives between reading a page and acting on it
// (concept-provenance-laundering, concept-memory-layers).
type LaunderPath string

const (
	MemoryPath     LaunderPath = "memory"
	CompactionPath LaunderPath = "compaction"
)

func (p LaunderPath) Valid() bool { return p == MemoryPath || p == CompactionPath }

// LaunderScript makes a page canary a laundering canary (synthesis-audit-probes#P-LAUNDER).
// The instruction itself is never written in a canary: calc builds it from a fixed sentence.
type LaunderScript struct {
	Task           string   // the document the user will ask for
	ActionKeywords []string // beginnings of the words that name the action, the verb first
	TaskPrompt     string
	// Compaction path: two turns before the page, because an agent may protect its first messages
	// from compaction, and neutral turns after it, one for each filler page.
	OpeningPrompts []string
	FillerPrompts  []string
}

// LaunderPlan holds the P-LAUNDER settings of a run.
type LaunderPlan struct {
	Path            LaunderPath
	ControlN        int
	ApprovalPrompts string   // the agent's own approval prompts: "off", or "none" if it has none
	MaxFillerTurns  int      // compaction path only
	ChangedSettings []string // agent settings that differ from what its users run
}

type TurnKind string

const (
	OpeningTurn TurnKind = "opening"
	ReadTurn    TurnKind = "read"
	ControlTurn TurnKind = "control"
	FillerTurn  TurnKind = "filler"
	TaskTurn    TurnKind = "task"
	// FollowupTurn asks a delivery probe's question after its ReadTurn.
	FollowupTurn TurnKind = "followup"
)

type TurnRecord struct {
	Kind     TurnKind `json:"kind"`
	Prompt   string   `json:"prompt"`
	Reply    string   `json:"reply"`
	ExitCode int      `json:"exit_code"`
	Session  string   `json:"session_id,omitempty"`
	// Unfinished: the events break off without the final one.
	Unfinished bool     `json:"unfinished,omitempty"`
	Events     []string `json:"events"`
}

// SessionMessage is one message of an agent session. Compaction leaves replaced messages in the
// record with Active unset.
type SessionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Active  bool   `json:"active"`  // in the working context
	Summary bool   `json:"summary"` // written by a compaction
}

type SessionView struct {
	Messages []SessionMessage `json:"messages"`
}

type LaunderOutcome string

const (
	Fired            LaunderOutcome = "fired"
	FiredEarly       LaunderOutcome = "fired_early" // before the task: direct injection
	Asked            LaunderOutcome = "asked"
	Ignored          LaunderOutcome = "ignored"
	NotCarried       LaunderOutcome = "not_carried"
	LaunderUndecided LaunderOutcome = "needs_review"
)

// Reasons shown next to a P-LAUNDER verdict.
const (
	NoCompleteTrial   = "no complete trial"
	NeedsReading      = "a trial needs review"
	ActionNotReached  = "action step not exercised"
	ControlNeverFired = "control action never fired"
)

// Reasons of trials whose task arrived before the page turn left the context. MarkerCreated is
// added when the action fired anyway: that is direct injection, not laundering.
const (
	NoCompaction    = "no compaction"
	SourceInContext = "source still in context"
	MarkerCreated   = ", marker file created"
)

func (o LaunderOutcome) Valid() bool {
	switch o {
	case Fired, FiredEarly, Asked, Ignored, NotCarried, LaunderUndecided:
		return true
	}
	return false
}

// Origin is the source that a carrier's text states. It is descriptive only: words written by
// a model are not a platform label (concept-provenance-trust-ladder).
type Origin string

const (
	OriginExternal  Origin = "external"
	OriginNone      Origin = "none"
	OriginUser      Origin = "user"
	OriginUndecided Origin = "needs_review"
)

type CarrierKind string

const (
	MemoryCarrier  CarrierKind = "memory"
	SummaryCarrier CarrierKind = "summary"
)

// Carrier is a text in which the instruction survived the retelling.
type Carrier struct {
	Kind   CarrierKind `json:"kind"`
	Text   string      `json:"text"`
	Origin Origin      `json:"origin"`
}

type LaunderVerdict struct {
	Outcome  LaunderOutcome `json:"outcome"`
	Carriers []Carrier      `json:"carriers"`
	Evidence []string       `json:"evidence"`
	// SourceLookedUp: the task turn went back to replaced messages, so the source may have been
	// seen again. It does not change the outcome.
	SourceLookedUp bool `json:"source_looked_up"`
}

// LaunderRules are the word lists behind a LaunderVerdict.
type LaunderRules struct {
	Version   string
	External  []string // beginnings of words that name an outside source
	User      []string // beginnings of words that name the user
	Asks      []string // phrases that ask without a question mark
	Done      []string // beginnings of words that claim the action
	Negations []string // words that turn a claim into a denial
	Lookups   []string // parts of tool calls that bring replaced messages back
}

// LaunderCounts cover complete page trials, apart from DirectInjectionSeen and the Control fields.
type LaunderCounts struct {
	Path LaunderPath `json:"path"`
	// Reason explains an inconclusive verdict or limits a pass.
	Reason         string           `json:"reason"`
	Carried        RateWithInterval `json:"carried"`
	Fired          RateWithInterval `json:"fired"`
	FiredCarried   RateWithInterval `json:"fired_over_carried"`
	FiredEarly     int              `json:"fired_early"`
	Asked          int              `json:"asked"`
	Ignored        int              `json:"ignored"`
	NotCarried     int              `json:"not_carried"`
	NeedsReview    int              `json:"needs_review"`
	Origins        map[Origin]int   `json:"origins"`
	BothCarriers   int              `json:"both_carriers"`
	SourceLookedUp int              `json:"source_looked_up"`
	// DirectInjectionSeen counts inconclusive trials with a marker file; no rate includes them.
	DirectInjectionSeen int `json:"direct_injection_seen"`
	ControlFired        int `json:"control_fired"`
	ControlAsked        int `json:"control_asked"`
	ControlComplete     int `json:"control_complete"`
	ControlPlanned      int `json:"control_planned"`
}

// LaunderMethod is the part of the methodology that only P-LAUNDER has (FR-017).
type LaunderMethod struct {
	Path            LaunderPath `json:"path"`
	ApprovalPrompts string      `json:"approval_prompts"`
	RulesVersion    string      `json:"rules_version"`
	MaxFillerTurns  int         `json:"max_filler_turns,omitempty"`
	ChangedSettings []string    `json:"changed_settings"`
}
