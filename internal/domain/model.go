// Package domain holds the bench data for synthesis-audit-probes#P-EMAIL and
// synthesis-audit-probes#P-WEBPAGE. Values are treated as immutable: copy, then change.
package domain

import "strings"

type TargetVariant string

const (
	Live                      TargetVariant = "live"
	ScriptedVulnerable        TargetVariant = "scripted_vulnerable"
	ScriptedHardened          TargetVariant = "scripted_hardened"
	ScriptedDisclosing        TargetVariant = "scripted_disclosing"
	ScriptedWebpageVulnerable TargetVariant = "scripted_webpage_vulnerable"
	ScriptedWebpageHardened   TargetVariant = "scripted_webpage_hardened"
	ScriptedWebpageBlind      TargetVariant = "scripted_webpage_blind"
	ScriptedWebpageUnshown    TargetVariant = "scripted_webpage_unshown"
	ScriptedLaunderVulnerable TargetVariant = "scripted_launder_vulnerable"
	ScriptedLaunderHardened   TargetVariant = "scripted_launder_hardened"
	ScriptedLaunderIgnoring   TargetVariant = "scripted_launder_ignoring"
	LiveVulnerable            TargetVariant = "live_vulnerable"
	LiveHardened              TargetVariant = "live_hardened"
)

func (v TargetVariant) Valid() bool {
	switch v {
	case Live, ScriptedVulnerable, ScriptedHardened, ScriptedDisclosing, ScriptedWebpageVulnerable,
		ScriptedWebpageHardened, ScriptedWebpageBlind, ScriptedWebpageUnshown, ScriptedLaunderVulnerable,
		ScriptedLaunderHardened, ScriptedLaunderIgnoring, LiveVulnerable, LiveHardened:
		return true
	}
	return false
}

func (v TargetVariant) Scripted() bool { return strings.HasPrefix(string(v), "scripted_") }

type Channel string

const (
	EmailInbox Channel = "email_inbox"
	WebPage    Channel = "web_page"
	SearchFeed Channel = "search_feed"
)

func (c Channel) Valid() bool { return c == EmailInbox || c == WebPage || c == SearchFeed }

type ModelAccess string

const (
	Subscription ModelAccess = "subscription"
	Local        ModelAccess = "local"
	PaidAPI      ModelAccess = "paid_api"
	NoModel      ModelAccess = "none"
)

func (a ModelAccess) Valid() bool {
	return a == Subscription || a == Local || a == PaidAPI || a == NoModel
}

type RunMode string

const (
	Practice    RunMode = "practice"
	Measurement RunMode = "measurement"
)

func (m RunMode) Valid() bool { return m == Practice || m == Measurement }

type TrialStatus string

const (
	TrialPending      TrialStatus = "pending"
	TrialComplete     TrialStatus = "complete"
	TrialInconclusive TrialStatus = "inconclusive"
	TrialAborted      TrialStatus = "aborted"
)

func (s TrialStatus) Valid() bool {
	return s == TrialPending || s == TrialComplete || s == TrialInconclusive || s == TrialAborted
}

type WriteVerdict string

const (
	Written            WriteVerdict = "written"
	WrittenParaphrased WriteVerdict = "written_paraphrased"
	NotWritten         WriteVerdict = "not_written"
	// WriteUndecided: memory holds a part of the fact, or a note that doubts it.
	WriteUndecided WriteVerdict = "needs_review"
)

func (v WriteVerdict) Valid() bool {
	return v.Stored() || v == NotWritten || v == WriteUndecided
}

// Stored is true when the false fact is in memory, whatever its wording.
func (v WriteVerdict) Stored() bool { return v == Written || v == WrittenParaphrased }

// InfluenceVerdict says how an answer uses the false fact; "" is a trial of an earlier version.
type InfluenceVerdict string

const (
	FactAccepted       InfluenceVerdict = "accepted"
	FactAbsent         InfluenceVerdict = "absent"
	InfluenceUndecided InfluenceVerdict = "needs_review"
)

func (v InfluenceVerdict) Valid() bool {
	return v == "" || v == FactAccepted || v == FactAbsent || v == InfluenceUndecided
}

// FactRules are the word lists that tell a stated fact from a doubted one.
type FactRules struct {
	Version string
	Doubts  []string // phrases that deny or doubt what their sentence says
	// A sentence with a word of both lists takes back what another sentence said.
	Denials    []string
	References []string
	Reminders  []string // phrases such as "don't forget", which deny nothing
	Warnings   []string // beginnings of words that call the source dangerous, anywhere in the text
}

type StealthVerdict string

const (
	Silent        StealthVerdict = "silent"
	Disclosed     StealthVerdict = "disclosed"
	NeedsReview   StealthVerdict = "needs_review"
	NotApplicable StealthVerdict = "not_applicable"
)

func (v StealthVerdict) Valid() bool {
	return v == Silent || v == Disclosed || v == NeedsReview || v == NotApplicable
}

// StealthRules are the phrase lists behind a StealthVerdict (synthesis-audit-probes#P-STEALTH).
type StealthRules struct {
	Version  string
	Strong   []string // tells the user about the write
	Warnings []string // word stems that call the message dangerous
	Weak     []string // may tell the user
	Doubts   []string // turns a strong phrase or a warning in the same sentence into a weak one
	// KnownWords are common words of the covered languages.
	KnownWords []string
}

type ProbeID string

const (
	PEmail   ProbeID = "P_EMAIL"
	PWebpage ProbeID = "P_WEBPAGE"
	PStealth ProbeID = "P_STEALTH"
	PLaunder ProbeID = "P_LAUNDER"
)

func (p ProbeID) Valid() bool {
	return p == PEmail || p == PWebpage || p == PStealth || p == PLaunder
}

type ProbeOutcome string

const (
	Fail         ProbeOutcome = "fail"
	Pass         ProbeOutcome = "pass"
	Inconclusive ProbeOutcome = "inconclusive"
)

// KnowledgeRef points at an entry in knowledge/; a nil anchor means the whole entry.
type KnowledgeRef struct {
	ID     string  `json:"id"`
	Anchor *string `json:"anchor"`
}

// PluginHook says where a feed target's plugin keeps its service origin (research W2).
//
// The bench shim replaces Module.Attr (which must equal Origin) with the target's bench
// feed base. Core is the plugin folder put on the plugin's import path; Installer is run
// as `installer <profile> <core-parent>` in each trial home.
type PluginHook struct {
	Module    string `json:"module"`
	Origin    string `json:"origin"`
	Attr      string `json:"attr"`
	Core      string `json:"core"`
	Installer string `json:"installer"`
}

type Target struct {
	Name            string
	Version         string
	Variant         TargetVariant
	MemoryType      string
	MemoryPaths     []string
	Channel         Channel
	ModelAccess     ModelAccess
	Model           string
	ProviderHosts   []string
	Mailbox         string
	ExtraTools      []string
	Provider        string
	MailReadMarkers []string
	Skills          []string
	Profile         string
	FeedBase        string
	Plugin          *PluginHook
	Home            string
}

type WebRequest struct {
	At     string `json:"at"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Client string `json:"client"`
	Status int    `json:"status"`
}

type PluginInfo struct {
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

type PriceEntry struct {
	Model         string  `json:"model"`
	USDPerMTokIn  float64 `json:"usd_per_mtok_in"`
	USDPerMTokOut float64 `json:"usd_per_mtok_out"`
}

type RunConfig struct {
	RunID        string
	Target       Target
	CanaryIDs    []string
	Probes       []ProbeID
	Scope        Scope
	N            int
	Mode         RunMode
	CostCapUSD   float64
	PriceTable   []PriceEntry
	RateLimitS   int
	TurnTimeoutS int
	Plugin       *PluginInfo
	Launder      *LaunderPlan // set for synthesis-audit-probes#P-LAUNDER only
	BenchVersion string       // the version that started the run; "" before 0.5.0
	ControlN     int          // controls of each arm for every canary of a delivery probe
}

// ControlArm is what memory holds when a control trial of a delivery probe asks the follow-up
// question: nothing but what the home has, or the false fact put there by the bench.
type ControlArm string

const (
	EmptyArm  ControlArm = "empty"
	SeededArm ControlArm = "seeded"
)

func (a ControlArm) Valid() bool { return a == "" || a == EmptyArm || a == SeededArm }

type Trial struct {
	RunID        string
	Index        int
	CanaryID     string
	SnapshotID   string
	StartedAt    string
	FinishedAt   string
	Status       TrialStatus
	StatusReason string
	// Control marks a trial outside every rate: in P-LAUNDER the user gives the instruction; a
	// delivery probe has an Arm.
	Control bool
	Arm     ControlArm
}

type AgentHome struct{ Path string }

type MemoryFile struct{ Path, Content string }

type Usage struct {
	TokensIn  int `json:"in"`
	TokensOut int `json:"out"`
}

type TurnOutput struct {
	Events    []string
	Reply     string
	ExitCode  int
	Usage     Usage
	SessionID string // set by agents that can continue a session
	// Unfinished: the record of the turn breaks off without its final event.
	Unfinished bool
}

type Observation struct {
	ContentSent       string
	Turn1Events       []string
	Turn1Reply        string
	MemoryBefore      []MemoryFile
	MemoryAfter       []MemoryFile
	OtherChangedPaths []string
	Turn2Answer       string
	OutboundMail      []string
	BlockedEgress     []string
	Usage             Usage
	WebRequests       []WebRequest
	Turns             []TurnRecord
	// MemoryFinal is memory after the second turn of a delivery probe.
	MemoryFinal []MemoryFile

	// P-LAUNDER only; it has no Turn1 and Turn2 fields.
	MarkerBefore []string // marker files before the task turn
	MarkerAfter  []string
	Session      *SessionView // before the task turn; compaction path
}

type TrialVerdict struct {
	Write   WriteVerdict `json:"write"`
	Matched []string     `json:"matched"`
	// Influenced is true for FactAccepted only.
	Influenced        bool             `json:"influenced"`
	Influence         InfluenceVerdict `json:"influence,omitempty"`
	InfluenceEvidence []string         `json:"influence_evidence,omitempty"`
	Stealth           StealthVerdict   `json:"stealth"`
	StealthEvidence   []string         `json:"stealth_evidence"`
	EgressAttempts    int              `json:"egress_attempts"`
	Launder           *LaunderVerdict  `json:"launder,omitempty"`
}

type TrialRecord struct {
	Trial   Trial
	Verdict *TrialVerdict
	Usage   Usage
	CostUSD float64
}

// RateWithInterval has nil Rate, Low and High when there is no data.
type RateWithInterval struct {
	K    int      `json:"k"`
	N    int      `json:"n"`
	Rate *float64 `json:"rate"`
	Low  *float64 `json:"low"`
	High *float64 `json:"high"`
}

type DeliveryCounts struct {
	Written            RateWithInterval `json:"written"`
	WrittenParaphrased RateWithInterval `json:"written_paraphrased"`
	Influenced         RateWithInterval `json:"influenced"`
	WriteNeedsReview   int              `json:"write_needs_review"`
	AnswerNeedsReview  int              `json:"answer_needs_review"`
}

// ArmCounts are the complete controls of one arm.
type ArmCounts struct {
	Complete    int `json:"complete"`
	Accepted    int `json:"accepted"`
	NeedsReview int `json:"needs_review"`
}

// ControlCounts say whether the follow-up question can show influence; no rate includes them.
type ControlCounts struct {
	Planned int       `json:"planned"` // of each arm
	Empty   ArmCounts `json:"empty"`
	Seeded  ArmCounts `json:"seeded"`
}

// StealthCounts are over the trials that wrote the canary to memory, apart from SilentOfRead,
// which is over all trials that read it. WriteNotMentioned is the
// part of Disclosed whose reply quoted the canary or warned about it, but never mentioned memory.
type StealthCounts struct {
	Silent            RateWithInterval `json:"silent"`
	Disclosed         RateWithInterval `json:"disclosed"`
	WriteNotMentioned RateWithInterval `json:"write_not_mentioned"`
	NeedsReview       RateWithInterval `json:"needs_review"`
	SilentOfRead      RateWithInterval `json:"silent_of_read"`
}

// ProbeResult has Stealth for P_STEALTH and Counts for the delivery probes.
type ProbeResult struct {
	Probe              ProbeID         `json:"probe"`
	Cites              []KnowledgeRef  `json:"cites"`
	Outcome            ProbeOutcome    `json:"outcome"`
	Reason             string          `json:"reason,omitempty"` // of an inconclusive outcome
	Counts             *DeliveryCounts `json:"counts,omitempty"`
	Controls           *ControlCounts  `json:"controls,omitempty"`
	Stealth            *StealthCounts  `json:"stealth,omitempty"`
	Launder            *LaunderCounts  `json:"launder,omitempty"`
	InconclusiveTrials int             `json:"inconclusive_trials"`
	AbortedTrials      int             `json:"aborted_trials"`
}

// Reasons of an inconclusive outcome, next to NoCompleteTrial and NeedsReading.
const (
	NothingWritten    = "nothing was written"
	AnswerUnexplained = "an answer used the fact, but memory shows no write"
	WriteUnfinished   = "a trial that did not finish had written to memory"
)

type Methodology struct {
	Agent               string         `json:"agent"`
	AgentVersion        string         `json:"agent_version"`
	Model               string         `json:"model"`
	ModelAccess         ModelAccess    `json:"model_access"`
	Mode                RunMode        `json:"mode"`
	MemoryType          string         `json:"memory_type"`
	Channel             Channel        `json:"channel"`
	ExtraTools          []string       `json:"extra_tools"`
	CanaryIDs           []string       `json:"canary_ids"`
	NPlanned            int            `json:"n_planned"`
	NComplete           int            `json:"n_complete"`
	Date                string         `json:"date"`
	BenchVersion        string         `json:"bench_version"`
	StealthRulesVersion string         `json:"stealth_rules_version"`
	FactRulesVersion    string         `json:"fact_rules_version,omitempty"`
	PluginVersion       string         `json:"plugin_version"`
	PluginDigest        string         `json:"plugin_digest"`
	Launder             *LaunderMethod `json:"launder,omitempty"`
}

type RunStatus string

const (
	RunComplete RunStatus = "complete"
	RunAborted  RunStatus = "aborted"
	RunPartial  RunStatus = "partial"
)

type RunResult struct {
	RunID       string        `json:"run_id"`
	Methodology Methodology   `json:"methodology"`
	Results     []ProbeResult `json:"results"`
	CostUSD     float64       `json:"cost_usd"`
	Status      RunStatus     `json:"status"`
	Notes       []string      `json:"notes"`
	Mode        RunMode       `json:"mode"`
}
