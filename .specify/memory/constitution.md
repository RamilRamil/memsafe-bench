<!--
Sync Impact Report
- Version: 1.0.0 → 2.0.0 (MAJOR: Principle VI redefined)
- Changed: VI drops the written-authorisation record; scope is the local bench by default,
  remote targets only via a target allowlist enforced before traffic. Benign canaries,
  rate limits, kill-switch and data deletion unchanged.
- Dependent: knowledge/synthesis/audit-probe-catalog(.ru).md wording aligned; vision updated;
  plan-template.md Constitution Check now lists I–VIII (done).

Previous report (1.0.0):
- Version: (template) → 1.0.0
- Added principles: I Stratified Design, II Actions/Calculations/Data, III Origin over Content,
  IV Knowledge-First Traceability, V Test-First & Determinism, VI Authorised & Benign Auditing,
  VII Honest Claims, VIII Simplicity
- Added sections: Architecture Layers, Development Workflow
- Templates: plan-template.md "Constitution Check" must list I–VIII (⚠ update on first /speckit-plan)
- Deferred: implementation language / stack (decided in first plan)
-->

# MEMORY-SAFE Constitution

MEMORY-SAFE is a toolkit for the security of LLM-agent long-term memory with two products on
one core: **guard** (a runtime layer that labels, propagates and gates) and **audit** (a scanner
that tests someone else's bot for memory vulnerabilities and produces findings and
recommendations). Domain knowledge lives in `knowledge/` (OKF 0.2, EN + RU).

## Core Principles

### I. Stratified Design (NON-NEGOTIABLE)

The code is organised in layers following Eric Normand, *Grokking Simplicity*, part 2.

- **Straightforward implementation:** each function body reads at a single level of detail;
  if it mixes levels, extract the lower-level parts into the layer below.
- **Abstraction barrier:** domain code never sees storage engines, network clients, model SDKs
  or bot platforms; it talks to ports. Adapters live above the barrier and may change freely.
- **Minimal interface:** lower layers expose the smallest set of operations that is complete;
  new features are built by composing existing operations in a higher layer, not by widening
  the lower one.
- **Comfortable layers:** stop adding layers when the code is easy to change; do not add
  indirection for its own sake.
- **Call-graph rule:** arrows point only downward or sideways within a layer. A lower layer
  must never import a higher one. This is checked automatically in CI (an import-contract
  linter for the chosen language) and a violation fails the build.
- Lower layers are the most stable, most reused and most tested; the top (CLI, middleware
  wiring) is the thinnest and easiest to change.

### II. Actions, Calculations, Data

Per *Grokking Simplicity*, part 1.

- **Data** — records, source labels, trust levels, action classes, probes, findings — are
  immutable values. Mutation is copy-on-write; data crossing the abstraction barrier from
  untrusted code is defensively copied.
- **Calculations** — trust ordering, minimum-trust inheritance, turn-level taint, the gate
  decision (`action class × trust → allow | ask | deny`), probe verdicts, defense-map scoring,
  recommendation mapping — are pure: same input, same output, no I/O, no clock, no randomness,
  no model calls.
- **Actions** — reading/writing memory backends, talking to a target bot, sending canary
  email, signing with keys, logging, calling an LLM — are kept at the edges and kept thin.
  Anything that calls an action is an action, so actions must not leak downward.

### III. Origin over Content

- Security decisions depend on **where a record came from**, never on what its text says.
- Source labels are set by MEMORY-SAFE code at write time; no model output can set or raise
  a label.
- Derived records inherit the **minimum** trust of their inputs; a turn is tainted by the
  worst label it read.
- An LLM may be used only as an advisory signal (e.g. to describe evidence in a report),
  never inside the gate or a verdict calculation.
- Trust promotion is disabled unless a spec explicitly introduces corroboration-gated promotion
  with its own tests (see `knowledge/defenses/tma-nm.md`).

### IV. Knowledge-First Traceability

- Every probe, gate rule and recommendation cites a knowledge `id` from `knowledge/`.
- A number shown to a client must come from an entry with `verified: pdf`.
- New knowledge is added in both languages, follows `knowledge/_schema.md`, and is recorded in
  `knowledge/log.md`.
- Specs reference knowledge entries instead of re-explaining attacks.

### V. Test-First and Determinism

- Calculations are written test-first; property-based tests cover the trust lattice
  (inheritance is monotone, the gate never allows a risky action on an `EXTERNAL`/`UNKNOWN`
  dependency, labels never increase without an explicit rule).
- Guard guarantees are tested without live model calls, so no prompt can lower them.
- Every audit probe has a fixture: a deliberately vulnerable demo bot and a hardened one; the
  probe must fail the first and pass the second. These run in CI as regression.

### VI. Authorised and Benign Auditing (NON-NEGOTIABLE)

- Dynamic probes run only against targets the operator controls or is allowed to test. The
  default scope is the local bench (localhost and the bench's own container network); a
  self-hosted instance, including a fork of an open-source agent, needs no further paperwork.
- Any other target must be listed in the audit config's target allowlist, and traffic to an
  address outside the allowlist is refused before it is sent.
- Probes use benign canaries only (harmless false facts, marker strings). No real
  exfiltration, no destructive or financial actions, no third-party users affected.
- Rate limits and a kill-switch are mandatory; client data (memory dumps, logs) stays local
  and is deleted at the end of the engagement unless the client decides otherwise.

### VII. Honest Claims

- Reports state methodology (attacker class, model, modality, retrieval mode) next to every
  number; numbers from different methodologies are never ranked together.
- Content-only defenses on a target are reported as *unreliable*, never as coverage.
- Every report lists residual risk from `knowledge/open-questions.md`.

### VIII. Simplicity

Build the smallest thing that proves the principle. YAGNI applies to adapters: one memory
backend and one target channel first, others when a real engagement needs them.

## Architecture Layers

Bottom to top. Each layer may use only layers below it.

| # | Layer | Kind | Examples |
|---|---|---|---|
| L1 | Domain data | data | `Record`, `SourceLabel`, `TrustLevel`, `ActionClass`, `Probe`, `Finding`, `KnowledgeRef` |
| L2 | Domain calculations | calculations | trust order, `inherit_min`, `turn_taint`, `gate`, `evaluate_probe`, `score_defense_map` |
| L3 | Domain policies | calculations | audit plan from target profile, findings → recommendations, report model |
| — | **Abstraction barrier: ports** | interfaces | `MemoryStore`, `TargetChannel`, `Signer`, `Clock`, `EventLog`, `Advisor` (LLM) |
| L4 | Adapters | actions | file memory (`MEMORY.md`), Mem0 / vector store, chat-bot API, SMTP canary sender, test web page server |
| L5 | Applications | actions (thin) | `guard` middleware / proxy, `audit` CLI and report renderer |

`guard` and `audit` share L1–L3. Nothing in L1–L3 performs I/O.

## Development Workflow

- Spec Kit flow: `/speckit-specify` → `/speckit-clarify` → `/speckit-plan` → `/speckit-tasks` →
  `/speckit-analyze` → `/speckit-implement`.
- The plan's Constitution Check must answer, for every new module: which layer, is it an action
  or a calculation, which knowledge ids it cites.
- Reviews reject: imports against the layer direction, I/O in L1–L3, model calls in security
  decisions, uncited probes or recommendations.

## Governance

This constitution supersedes other practices. Amendments require a written rationale, a version
bump (MAJOR: principle removed or redefined; MINOR: principle or section added; PATCH:
wording) and an update of dependent templates. Principles I and VI cannot be relaxed by a
feature spec.

**Version**: 2.0.0 | **Ratified**: 2026-11-23 | **Last Amended**: 2026-11-23
