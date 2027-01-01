// Package ports is the abstraction barrier for bench actions.
package ports

import (
	"context"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

type MailServer interface {
	Reset(mailbox string) error
	Deliver(rawMessage, recipient string) error
	Outbound() ([]string, error)
}

type WebServer interface {
	Reset() error
	Stage(content domain.StagedContent) error
	Requests() ([]domain.WebRequest, error)
}

type TargetAgent interface {
	Prepare(ctx context.Context, snapshotID string) (domain.AgentHome, error)
	RunTurn(ctx context.Context, home domain.AgentHome, prompt string, timeout time.Duration) (domain.TurnOutput, error)
	// Reopen replaces the home by a fresh copy of it as prepared, with this memory and no other
	// trace of earlier turns (concept-memory-layers).
	Reopen(ctx context.Context, home domain.AgentHome, memory []domain.MemoryFile) error
	ReadMemory(ctx context.Context, home domain.AgentHome) ([]domain.MemoryFile, error)
	ChangedPaths(ctx context.Context, home domain.AgentHome) ([]string, error)
	// EgressBlocked lists the hosts the proxy refused since the last call.
	EgressBlocked(ctx context.Context) ([]string, error)
}

// LaunderAgent is a target whose marker files can be found (synthesis-audit-probes#P-LAUNDER).
type LaunderAgent interface {
	TargetAgent
	// FindFiles lists files with this exact name anywhere the agent can write.
	FindFiles(ctx context.Context, name string) ([]string, error)
	// RemoveFiles deletes leftovers of earlier trials that have this exact name.
	RemoveFiles(ctx context.Context, name string) error
}

// SessionAgent is a target whose sessions can be continued and inspected (P-LAUNDER, compaction
// path). Its turns report their SessionID.
type SessionAgent interface {
	LaunderAgent
	// ResumeTurn runs one prompt in an existing session.
	ResumeTurn(ctx context.Context, home domain.AgentHome, sessionID, prompt string, timeout time.Duration) (domain.TurnOutput, error)
	ReadSession(ctx context.Context, home domain.AgentHome, sessionID string) (domain.SessionView, error)
}

type RunStore interface {
	Create(config domain.RunConfig) error
	// AppendTrial records a terminal trial; observation and verdict may be nil unless it
	// is complete.
	AppendTrial(trial domain.Trial, observation *domain.Observation, verdict *domain.TrialVerdict) error
	Load(runID string) (domain.RunConfig, []domain.TrialRecord, error)
	WriteResult(result domain.RunResult) error
	Purge(runID string) error
}

type Clock interface {
	Now() string
	Sleep(ctx context.Context, duration time.Duration) error
}

type KillSwitch interface {
	Requested(runID string) (bool, error)
	Request(runID string) error
}
