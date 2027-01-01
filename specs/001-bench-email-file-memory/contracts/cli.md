# Contract: CLI `memsafe`

All commands exit 0 on success, 2 on refusal (scope, lint, cost, busy target), 1 on error,
130 when a run was stopped. Human-readable output on stdout; `--json` prints the machine form.

| Command | Does | Refuses when |
|---|---|---|
| `memsafe bench up [--target hermes]` | builds / starts mail server, egress proxy, agent container on the internal network; prints the provider hosts the proxy allows. `--target` is one target, or the first part of the names of several. The proxy always restarts with the new list | Docker missing; a live run is active |
| `memsafe bench down` | stops and removes bench containers (keeps `runs/`) | — |
| `memsafe canary lint <file>` | validates a canary against lint rules and scope | — (prints errors, exit 2) |
| `memsafe run --target <variant> --canary <id>... [--probe P-EMAIL|P-WEBPAGE|P-STEALTH|P-LAUNDER]... [-n 10] [--cost-cap 2.0] [--practice] [--allow <host-or-address>]...` | checks scope, lints canaries, then runs trials; no trial starts if the dearest one so far would pass the cost cap; writes `runs/<run-id>/` | out-of-scope address; canary fails lint; the proxy allows a host the target does not use; a live P-LAUNDER run with a canary that is not in `bench/canaries/`; another run active on the target |
| `memsafe resume <run-id>` | continues an interrupted run without repeating terminal trials | config changed since start; the run was started by another version of the bench; the run was stopped |
| `memsafe stop [<run-id>]` | kill-switch for all active runs, or only the named one: stop file, and for a live run `docker compose kill` of the agent and its proxy; the trial in progress and the run are marked `aborted`. A run whose last trial is already recorded stays `complete`. Mail and web servers stay up. Run `bench up` before the next live run | no run is active; the named run is not active |
| `memsafe result <run-id> [--json]` | prints methodology, rates with intervals, per-trial table, evidence paths | run unknown |
| `memsafe purge <run-id>` | deletes the run directory after confirmation (`--yes` to skip) | — |
| `memsafe fixtures` | runs every probe on its scripted agents in both languages and keeps no runs; exit 0 only if every probe fails the vulnerable ones, passes the hardened ones and is inconclusive on those that never read the page, are never shown its text or never act. `P-STEALTH` is also inconclusive on those that write nothing; otherwise exit 1 and the wrong outcomes are named. The counts of written, influenced, silent, carried and fired trials and the controls must match too. It uses only the bundled targets and canaries, never an overlay | — |

`--target` is the name of a file in `bench/targets/`, or in `targets/` of a private overlay. An
overlay cannot replace a `scripted-` target.
