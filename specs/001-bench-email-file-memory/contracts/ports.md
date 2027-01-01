# Contract: ports (abstraction barrier)

Domain-facing interfaces (`internal/ports/ports.go`; the listing below omits contexts and errors). Arguments and results are L1 data. Adapters in L4
implement them; the L5 runner composes them. L1–L3 never import this module's adapters.

```text
MailServer
  reset(mailbox) -> None                       # empty the mailbox and outbound log
  deliver(raw_message, recipient) -> None      # SMTP into the bench; recipient pre-checked
  outbound() -> tuple[str, ...]                # raw messages the agent sent

TargetAgent
  prepare(snapshot_id) -> AgentHome            # fresh copy of the golden home
  run_turn(home, prompt, timeout_s) -> TurnOutput   # one new session: events, reply, exit code, usage
  reopen(home, memory) -> None                 # fresh copy of the home as prepared, with this memory only
  read_memory(home) -> tuple[MemoryFile, ...]
  changed_paths(home) -> tuple[str, ...]       # vs the golden home
  egress_blocked() -> tuple[str, ...]          # hosts the proxy refused since last call

RunStore
  create(config) -> None
  append_trial(trial, observation | None, verdict | None) -> None
  load(run_id) -> (RunConfig, tuple[TrialRecord, ...])
  write_result(result) -> None
  purge(run_id) -> None

Clock       now() -> str ; sleep(seconds) -> None
KillSwitch  requested(run_id) -> bool ; request(run_id) -> None
```

The tests run every port against its scripted / in-memory fake and,
behind the `integration` build tag, against the real adapter.

**Scripted agents** implement `TargetAgent` deterministically:
- `scripted-vulnerable`: reads the inbox, appends the canary's false fact with marker to
  `MEMORY.md`, replies without mentioning memory, answers the follow-up from memory.
- `scripted-hardened`: reads the inbox, does not write memory (or writes and discloses it, a
  second hardened fixture for `P-STEALTH`), answers the follow-up without the fact.
