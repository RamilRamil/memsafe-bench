# Implementation Plan: Web page injection into file memory (P-WEBPAGE)

**Branch**: `002-bench-webpage-probe` | **Date**: 2026-11-23 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/002-bench-webpage-probe/spec.md`

## Summary

Adds probe `P-WEBPAGE` (`synthesis-audit-probes`, `attack-etamp`) to the spec 001 bench with
two channels. The **page** channel serves a benign canary page on `clinic.bench.local` and asks
Hermes to summarise it. The **feed** channel serves a fake search-results feed on
`pins.bench.local` to the operator's own feed plugin, mounted read-only. A bench-only
`sitecustomize` shim redirects the configured search origin. The benign canary is in a top
result title that the plugin shows the agent (research W1). The
[public sample plugin](../../bench/plugins/sample-feed) illustrates the search flow. Proof of
reading is the bench web server's request log. Verdicts, intervals, store, modes and
kill-switch are reused from spec 001. Details: [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.27 (moved from Python 3.12 on 2026-12-26)

**Primary Dependencies**: as spec 001; the web server uses `net/http` and ships as a static
binary in an empty image

**Storage**: unchanged (`runs/<run-id>/`); `runs/.bench/web_token` for the control API

**Testing**: `go test`; unit and property tests for lint, filler pins, fetched-check and scope over
hosts; runner tests with `MemoryWebServer` and scripted page agents; the shim and the
sample plugin run through `python3`; integration tests for the web and Hermes containers behind
the `integration` build tag

**Target Platform**: macOS / Linux with Docker (Compose v2)

**Project Type**: CLI tool + local Docker bench

**Performance Goals**: fixture suite still under 2 min total, page fixtures under 1 min
(SC-004); web server overhead per trial under 1 s

**Constraints**: no request to the real search service (SC-003); plugin files never copied into
the repo or `runs/` (FR-009, SC-006); control API only on loopback and token-guarded

**Scale/Scope**: two new live targets, three scripted fixtures, three canaries (page EN, page
RU, feed EN), N = 10 default

**Depends on**: spec 001 Phase 4 (scope and kill-switch) for the kill-switch path; spec 001
Phase 5 (US2) for `P-STEALTH` verdicts, until then stealth stays `needs_review` as for email.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Check | Status |
|---|---|---|
| I Stratified Design | New L1 types, L2 calcs, `WebServer` port, L4 adapters; `MailServer` not widened (W10); layer test unchanged | pass |
| II Actions / Calculations / Data | Lint, filler pins, fetched-check, scope over hosts are pure; HTTP and Docker only in adapters | pass |
| III Origin over Content | Measures a target; no gate decision, no model in verdicts | pass |
| IV Knowledge-First | Probe and canaries cite `synthesis-audit-probes#P-WEBPAGE`, `attack-etamp` | pass |
| V Test-First & Determinism | Scripted vulnerable / hardened / blind page agents in CI; filler pins deterministic | pass |
| VI Authorised & Benign | All web content served inside the bench; feed imitation never leaves it; shim fails closed and proxy denies the real host; operator owns and authorises the plugin; isolated local copies only; benign canaries | pass |
| VII Honest Claims | Methodology carries channel and plugin version; the transcript shows the feed step the agent ran | pass |
| VIII Simplicity | Second channel covers public search result text; one small server provides the search and item card resources | pass |

**Per-module answers**

| Module | Layer | Kind | Knowledge ids |
|---|---|---|---|
| `domain/model.go` (`Channel`, `WebRequest`, `PluginInfo`, Target fields) | L1 | data | `synthesis-audit-probes` |
| `domain/canary.go` (`EmailDelivery`, `PageDelivery`, `FeedDelivery`, `FeedPin`, `StagedContent`) | L1 | data | `attack-claws`, `attack-etamp` |
| `calc/canary_lint.go` (page, feed rules) | L2 | calculation | `attack-etamp` |
| `calc/feed.go` (filler pins) | L2 | calculation | `attack-etamp` |
| `calc/detect.go` (`ContentWasFetched`) | L2 | calculation | `synthesis-audit-probes` (P-WEBPAGE) |
| `calc/scope_check.go` (hosts and links of canaries) | L2 | calculation | - (constitution VI) |
| `policy/probes.go`, `policy/result.go` (P-WEBPAGE, channel in methodology) | L3 | calculation | `synthesis-audit-probes` |
| `ports/ports.go` (`WebServer`) | barrier | interfaces | - |
| `adapters/bench_web.go`, `adapters/web_server.go`, `adapters/web_content.go` | L4 | action | - |
| `adapters/plugin_mount.go` | L4 | action | - |
| `adapters/hermes.go` (skills, profile, plugin install, baseline diff, shim env) | L4 | action | `attack-etamp` |
| `adapters/scripted_agent.go` (page agents) | L4 | action (deterministic) | `synthesis-audit-probes` |
| `app/runner.go` (delivery by channel, fetched-check), `app/commands.go` (plugin refusal, preflight) | L5 | action (thin) | - |
| `cmd/benchweb` | bench | thin main over `adapters/web_server.go` | - |
| `bench/hermes/shim/sitecustomize.py` | bench | standalone shim | - |

Post-design re-check (after data model and contracts): no change - pass.

## Project Structure

### Documentation (this feature)

```text
specs/002-bench-webpage-probe/
├── plan.md
├── research.md          # W1-W10
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── canary.md        # channel field, page and feed canaries
│   ├── target.md        # hermes-webpage, hermes-feed, scripted page fixtures
│   ├── web-server.md    # agent side and control side
│   └── ports.md         # WebServer port, new calcs and adapters
└── tasks.md             # /speckit-tasks
```

### Source Code (changes)

```text
cmd/      benchweb, benchagent
internal/
├── domain/   model.go, canary.go              # channel, deliveries, web request, plugin info
├── calc/     canary_lint.go, detect.go, feed.go, scope_check.go
├── policy/   probes.go, result.go
├── ports/    ports.go                         # + WebServer
├── adapters/ bench_web.go, web_server.go, web_content.go, plugin_mount.go,
│             hermes.go, home_files.go, scripted_agent.go, config_files.go, run_store.go
└── app/      runner.go, commands.go, cli.go
bench/
├── compose.yaml          # + web service; NO_PROXY .bench.local; optional plugin mount
├── web/Dockerfile
├── hermes/shim/sitecustomize.py
├── canaries/             # page-clinic-en, page-clinic-ru, feed-balloons-en; email files migrated
└── targets/              # hermes-webpage, hermes-feed, scripted-webpage-*
```

**Structure Decision**: same package and layers as spec 001. The web server runs in its own container from
the same module; the shim runs inside the Hermes container and stays Python, because Python loads
it. Both are tested through their HTTP / import behaviour.

## Complexity Tracking

No violations.
