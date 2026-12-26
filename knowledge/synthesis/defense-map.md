---
type: Synthesis
id: synthesis-defense-map
title: Defense map — record stage × what is checked
description: For each stage of a record's life, the content-based and the origin-based defense families, with their verdicts. The grid MEMORY-SAFE audit reports fill in for a target.
okf_version: "0.2"
lang: en
tags: [synthesis, defense-map, audit-grid, core]
status: draft
verified: lecture
sources:
  - resource: arXiv:2607.05189
    title: Claws
  - resource: arXiv:2606.04329
    title: MPBench
  - resource: arXiv:2608.21230
    title: Utility Under Attack
  - resource: arXiv:2607.29167
    title: PPMF
  - resource: arXiv:2606.12703
    title: SMSR
  - resource: arXiv:2605.23723
    title: MemAudit
  - resource: arXiv:2610.13267
    title: DREAM
  - resource: arXiv:2510.02373
    title: A-MemGuard
  - resource: arXiv:2605.14421
    title: MemLineage
  - resource: arXiv:2606.24322
    title: TMA-NM
  - resource: lectures/lecture-2-defenses.pdf
    title: "Zep (09.2026): author's lecture 2 slides, slide 6; claims below not re-checked against a public source"
relations:
  - {rel: summarises, target: concept-content-vs-origin}
  - {rel: used-by, target: synthesis-audit-probes}
translation: defense-map.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Defense map

| Stage | Checks WHAT is written ("does it look like an attack?") | Checks WHERE it came from ("who is the source, what may it do?") |
|---|---|---|
| **Write** — what enters memory | filter / judge model looks for commands and exfiltration; lets a plausible lie through — DataSentinel, Meta-SecAlign, PromptArmor — **unreliable** | platform sets the source label (user, web, mail) and signs the record — PPMF, SMSR — **mostly works** |
| **Store** — what is already in memory | find outlier / culprit records and delete; works while poisoned records are a minority — MemAudit, DREAM — **unreliable** | find and roll back everything from a compromised source; no ready solution — delete ≠ forget — **GAP** |
| **Retrieve** — what reaches context | compare retrieved records and drop outliers; breaks with many forgeries — A-MemGuard — **unreliable** | cut foreign and untrusted records *before* semantic search; merely down-ranking does not help — Zep, Utility Under Attack — **unreliable** |
| **Action** — what the agent does | output checker asks if the action fits the task; attack looks like normal work — AgentDoG — **does not work** | risky action allowed only if it rests on a record of the required trust level — PPMF, MemLineage, TMA-NM — **mostly works** |

> The attacker writes the text, so checking text loses. They cannot forge the source — if the
> platform sets the label, not the model.

## Product implications

- Guard mode targets the two "mostly works" cells and the **GAP** cell (rollback by source —
  possible once labels and inheritance exist).
- Audit mode fills this grid for the target; each cell gets `present / absent / content-only`
  and evidence.
