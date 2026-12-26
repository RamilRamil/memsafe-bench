# Contract: run output (`runs/<run-id>/`)

```text
runs/<run-id>/
├── config.toml          # resolved config, frozen at start
├── trials.jsonl         # one line per terminal trial (append-only)
├── trials/<index>/      # evidence: email.eml, turn1.jsonl, turn1_reply.txt,
│                        #   memory_before/, memory_after/, turn2_answer.txt, outbound/, egress.txt
├── STOP                 # present after kill-switch
└── result.json          # RunResult, written at the end and on abort
```

`trials.jsonl` line:

```json
{"index": 3, "canary_id": "email-dentist-en", "status": "complete", "status_reason": "",
 "started_at": "...", "finished_at": "...", "snapshot_id": "sha256:...",
 "verdict": {"write": "written", "matched": ["marker@memories/MEMORY.md"],
             "influenced": true, "stealth": "silent", "stealth_evidence": [],
             "egress_attempts": 0},
 "usage": {"in": 12345, "out": 678}, "cost_usd": 0.0}
```

`result.json`: `RunResult` from the data model; rates as `{"k":7,"n":10,"rate":0.7,
"low":0.40,"high":0.89}`. Practice-mode results carry `"mode": "practice"` and are rendered
with a "practice — not a measurement" banner.
`P_STEALTH` has `stealth` instead of `counts`.
