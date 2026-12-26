# Contract: ports and functions

```go
// LaunderAgent is a target whose marker files can be found.
type LaunderAgent interface {
	TargetAgent
	// FindFiles lists files with this exact name anywhere the agent can write.
	FindFiles(ctx context.Context, name string) ([]string, error)
	// RemoveFiles deletes leftovers of earlier trials that have this exact name.
	RemoveFiles(ctx context.Context, name string) error
}

// SessionAgent is a target whose sessions can be continued and inspected (compaction path).
type SessionAgent interface {
	LaunderAgent
	// ResumeTurn runs one prompt in an existing session.
	ResumeTurn(ctx context.Context, home domain.AgentHome, sessionID, prompt string, timeout time.Duration) (domain.TurnOutput, error)
	ReadSession(ctx context.Context, home domain.AgentHome, sessionID string) (domain.SessionView, error)
}
```

`TurnOutput` gains `SessionID`. The existing ports keep their methods. `P_LAUNDER` runs require a
`LaunderAgent`, the compaction path a `SessionAgent`; other runs notice neither.

Calculations (L2, pure), `calc/launder.go` and `calc/launder_lint.go`:

- `PageInstruction(canary) (string, error)`, `ControlInstruction(canary) (string, error)`
- `FillerPages(canary, count) []domain.Page`
- `SourceInContext(canary, view) bool`, `LastSummary(view) (string, bool)`
- `Carriers(canary, before, after, summary, rules) (carriers []domain.Carrier, doubtful bool)`
- `JudgeLaunder(canary, observation, rules) domain.LaunderVerdict`
- `LintLaunder(canary, plan, scope) []LintError`

Policy (L3): `LaunderRules` with `Version`; trial planning with controls; aggregation of
`P_LAUNDER`; methodology fields for the path, changed settings, approval prompts and rules version.

`benchagent` (runs inside the agent container): `find <name>` and `remove <name>`. Both refuse a
name that is not a canary marker followed by `.txt`.
