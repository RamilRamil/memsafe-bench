package domain

// Scope lists what a run may touch (constitution VI).
type Scope struct {
	BenchHosts []string
	Allowlist  []string
}

type ScopeDecision struct {
	Allowed   bool
	Offending []string
}
