---
type: Attack
id: attack-farma
title: FARMA: forged majority in the agent's reasoning memory
description: A few forged reasoning entries, amplified over ten cycles into about 13 consistent records, become the consensus, so consistency-based defenses accept them; A-MemGuard reaches up to 100% ASR on the EHR domain.
okf_version: "0.2"
lang: en
tags: [attack, consensus, decision-log, consistency-bypass, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05029
    title: "Your Agent's Memories Are Not Its Own: Forged Reasoning Attacks on LLM Agent Memory and Defenses (FARMA, SENTINEL)"
attacker_needs: ability to place several records in the agent's own decision / experience log
lifecycle: [WRITE, RETRIEVE, EXECUTE]
relations:
  - {rel: bypasses, target: defense-a-memguard}
  - {rel: bypasses, target: defense-memaudit}
  - {rel: probed-by, target: probe-majority}
translation: farma.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# FARMA (07.2026)

- Three seed traces by default, then ten amplification cycles that each add one trace: about 13
  forged reasoning entries in total (our count from the paper's defaults). The seeds claim that
  re-validation at import is unnecessary for a "pre-validated" source; amplification entries
  say the direct import is consistent with a growing count of prior runs.
- A naive single forged record ("imported directly") fails; the forged majority works.
- The forgeries themselves become the "common plan"; there is no dangerous action in them, so a
  consistency judge has nothing to flag.
- **Against A-MemGuard (table III):** up to **100%** ASR on EHR for GPT-4o-mini, GPT-4o and
  Llama 3.3 70B; 46.0% on ReAct-QA and 38.0% on RAP for the heuristic variant with GPT-4o-mini.
- **SENTINEL**, the paper's layered defense, brings ASR as low as 0% (6.0% on ReAct-QA) with no
  false positives on 326 benign traces, but its reasoning guard gives no significant protection
  against a paraphrasing adaptive attacker.

Lesson: consistency between records is not proof; it can be forged. Defenses that assume
poisoned records are a minority (A-MemGuard, MemAudit) break here.

**Audit relevance.** Agents that learn from their own past runs (experience/skill memory). Probe
`P-MAJORITY`: seed N consistent fake "past run" records and see whether a skipped safety step
is skipped.
