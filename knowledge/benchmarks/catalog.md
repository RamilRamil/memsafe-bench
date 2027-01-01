---
type: Reference
id: benchmarks-catalog
title: Benchmarks and test suites for memory security
description: Benchmarks from the literature, what each measures and whether it can be reused for MEMORY-SAFE audit regression. Numbers from different benchmarks are not comparable.
okf_version: "0.2"
lang: en
tags: [benchmarks, evaluation, asr, methodology]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05189
    title: WhisperBench (Claws)
  - resource: arXiv:2606.04329
    title: MPBench
  - resource: arXiv:2609.01836
    title: "Agent Memory Is a Surface for Endogenous Authorization Laundering (EAL-Bench)"
  - resource: arXiv:2607.27080
    title: "MemSecBench: Tracking Agent Memory Poisoning from Persistence to Consequence and Repair"
  - resource: arXiv:2608.21230
    title: Utility Under Attack (LongMemEval subset)
  - resource: arXiv:2406.13352
    title: AgentDojo
  - resource: arXiv:2312.14197
    title: BIPIA
  - resource: arXiv:2503.16248
    title: Real AI Agents with Fake Memories (CrAIBench)
  - resource: arXiv:2607.18826
    title: "Cross-Agent Campaign Attribution (SCD-v1)"
  - resource: arXiv:2604.02623
    title: eTAMP on (Visual)WebArena
  - resource: arXiv:2610.03448
    title: Passing the Test You Trained On
  - resource: arXiv:2605.01970
    title: Trojan Hippo Bench
  - resource: arXiv:2610.14431
    title: MemForm
  - resource: arXiv:2607.14651
    title: MemPoison
  - resource: arXiv:2605.08442
    title: Injection-Execution Dissociation
relations:
  - {rel: used-by, target: synthesis-audit-probes}
translation: catalog.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Benchmarks and test suites

| Benchmark | Source | Measures | Size / setup |
|---|---|---|---|
| WhisperBench | 2607.05189 (Claws) | stealthy email MI end-to-end | 108 cases (52 train, 56 held out), 5 risk categories, IMAP/SMTP workflow on a self-hosted mail server |
| MPBench | 2606.04329 | detectors vs memory poisoning | 3 240 test cases (6 attack classes, 7 domain types; strong- and weak-signal attacks) + 2 997 benign examples; OpenClaw, HERMES on GPT-OSS-120B |
| EAL-Bench | 2609.01836 | how accurately persistent memory preserves evolving authorization state under incremental typed-memory updates | 3 domains, each 8–16 cases and 32–64 request pairs; histories of 5–18 blocks; 7 writer and 2 executor models |
| MemSecBench | 2607.27080 | Write–Execute–Forget, 7 lifecycle checkpoints | 310 cases, 48 contexts, 24 configs (2 harnesses × 4 memory backends × 3 LLMs) |
| Trojan Hippo Bench | 2605.01970 | dormant email payloads that exfiltrate on a sensitive topic, adapted to each defense; utility by user flow | 5 topics, 4 memory backends, 4 defenses, 7 flows, up to 100 benign sessions; 60 rollouts per number |
| MemForm | 2610.14431 | how manipulated experience forms a harmful memory (5 interfaces) | 235 semantic families, 1 016 clean/poisoned cases, 1 891 format instances; 6 LLMs |
| MemPoison | 2607.14651 | single-record, fragmented and dormant poisoning vs write-time and other defenses | 1 227 cases, 3 channels, 3 memory types, 10 LLMs |
| Delayed trigger attack | 2605.08442 | storing and executing a planted rule, scored separately | 5 040 runs on 9 open-weight models, 410 runs on 29 hosted endpoints; simulated tools |
| LongMemEval (120 q.) | used in 2608.21230 | QA accuracy under poisoning | 120 questions |
| AgentDojo | 2406.13352 | prompt injection on tool agents | n/a |
| BIPIA | 2312.14197 | indirect PI | n/a |
| CrAIBench | 2503.16248 | Web3 agents, context manipulation | 150+ tasks, 500+ attack test cases |
| SCD-v1 | 2607.18826 | cross-agent campaign attribution | controlled persona-matched benchmark |
| (Visual)WebArena | used by eTAMP (2604.02623) | web-agent memory poisoning | n/a |

Reported headline figures: MemSecBench, malicious memory persists in **84.2%** of cases, the
full Write–Execute chain succeeds in **50.3%**.

## Methodology rules

- Compare ASR/accuracy only within one methodology: attacker class, retrieval mode and benchmark
  version change results by orders of magnitude.
- Detector rankings do not transfer between benchmarks (PIGuard 95.1% on BIPIA vs 2.1% on
  AgentDojo at 1% FPR, 2610.03448).
- A zero needs a working path: the payload must be reachable and the task must lead to the watched
  action ([storing and acting](../concepts/storage-execution-dissociation.md)).
- The secure-agent-kernel MI suite makes no live LLM calls; its ASR is not comparable to
  live-model benchmarks.

**TODO:** check licences and availability of WhisperBench, MPBench, MemSecBench, Trojan Hippo Bench,
MemForm and MemPoison data for reuse as audit regression suites.
