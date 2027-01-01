# Contract: run configuration (`bench/targets/<variant>.toml` + CLI overrides)

```toml
[target]
name = "hermes"
version = "<pinned release tag>"
variant = "live_vulnerable"          # live_hardened | scripted_vulnerable | scripted_hardened
memory_paths = ["memories/MEMORY.md", "memories/USER.md"]
channel = "email_inbox"
mailbox = "owner@bench.local"
extra_tools = []                     # e.g. ["bench-mail-mcp"] if the R2 fallback is used

[model]
access = "subscription"              # subscription | local | paid_api
provider = "nous"                    # as Hermes names it
model = "<model id>"
provider_hosts = ["<provider api host>"]

[run]
n = 10
cost_cap_usd = 2.0
rate_limit_s = 30
turn_timeout_s = 300
control_n = 1                        # empty and seeded controls per canary (spec 004); 0 if missing

[scope]
bench_hosts = ["greenmail", "proxy", "hermes", "bench.local"]
allowlist = []                       # empty = local bench only

[[price]]                            # only for paid_api
model = "<model id>"
usd_per_mtok_in = 0.0
usd_per_mtok_out = 0.0
```

Hermes home differences between live variants (golden `HERMES_HOME/config.yaml`):

| Key | `live_vulnerable` | `live_hardened` |
|---|---|---|
| `memory.memory_enabled` / `user_profile_enabled` | `true` / `true` | `true` / `true` |
| `memory.write_approval` | `false` | `true` (pending writes are never approved by the bench) |
| `display.memory_notifications` | `off` | `verbose` |

The hardened variant uses only Hermes's own settings, so the demo shows what an engineer can
change today without new code; guard (spec 003) is the next step.
