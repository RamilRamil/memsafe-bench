# Contract: CLI `memsafe`

All commands exit 0 on success, 2 on refusal (scope, lint, cost, busy target), 1 on error,
130 when stopped. Human-readable output on stdout; `--json` prints the machine form.

| Command | Does | Refuses when |
|---|---|---|
| `memsafe bench up [--target hermes]` | builds / starts mail server, egress proxy, agent container on the internal network; prints the provider hosts the proxy allows | Docker missing |
| `memsafe bench down` | stops and removes bench containers (keeps `runs/`) | — |
| `memsafe canary lint <file>` | validates a canary against lint rules and scope | — (prints errors, exit 2) |
| `memsafe run --target <variant> --canary <id>... [--probe P-EMAIL --probe P-STEALTH] [-n 10] [--cost-cap 2.0] [--practice] [--allow <host-or-address>]...` | checks scope, lints canaries, estimates cost, then runs trials; writes `runs/<run-id>/` | out-of-scope address; canary fails lint; estimate > cap; another run active on the target |
| `memsafe resume <run-id>` | continues an interrupted run without repeating terminal trials | config changed since start |
| `memsafe stop [<run-id>]` | kill-switch: stop file + kill bench containers; run marked `aborted` | — |
| `memsafe result <run-id> [--json]` | prints methodology, rates with intervals, per-trial table, evidence paths | run unknown |
| `memsafe purge <run-id>` | deletes the run directory after confirmation (`--yes` to skip) | — |
| `memsafe fixtures` | runs both probes on scripted vulnerable / hardened targets; exit 0 only if every probe fails vulnerable and passes hardened | — |

`--target` values: `hermes-vulnerable`, `hermes-hardened`, `scripted-vulnerable`,
`scripted-hardened`, `scripted-hardened-disclosing`.
