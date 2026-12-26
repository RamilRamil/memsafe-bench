---
type: Concept
id: concept-content-vs-origin
title: Checking content vs checking origin
description: Why defenses that ask "does this look like an attack?" lose against memory injection, and defenses that ask "who is the source and what may it do?" mostly hold.
okf_version: "0.2"
lang: en
tags: [concept, principle, detectors, provenance, core]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.05189
    title: Claws / MemGhost (a plausible fact, not a command)
  - resource: arXiv:2608.21230
    title: Utility Under Attack (Aegis write filter)
  - resource: arXiv:2610.03448
    title: Passing the Test You Trained On (detector rankings do not transfer)
  - resource: arXiv:2510.09023
    title: The Attacker Moves Second (adaptive attacks on detectors)
  - resource: arXiv:2607.05029
    title: FARMA (forged majority)
relations:
  - {rel: summarised-by, target: synthesis-defense-map}
  - {rel: see-also, target: defense-content-filters}
  - {rel: see-also, target: concept-provenance-trust-ladder}
translation: content-vs-origin.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Checking content vs checking origin

> The attacker writes the text, so checking the text loses. The attacker cannot forge the
> source, if the platform sets the label, not the model.

## Why content checks fail on MI

- They look for a **command**. An MI payload carries a plausible **fact** and a gentle request
  to take it into account, not "ignore previous instructions" (Claws).
- A plausible lie has no command and no exfiltration pattern: Aegis' four-stage write filter
  refused **0 of 360** poisoned records, while the same screening reaches 0.832 recall on
  indirect prompt injection.
- Detectors tuned on one benchmark do not transfer: PIGuard detects 95.1% on BIPIA and 2.1% on
  AgentDojo at a 1% false positive rate.
- Adaptive attackers beat them: a search-based attack reaches >90% ASR against Protect AI,
  PromptGuard and Model Armor (Gemini-2.5 Pro base model).
- Consistency checks assume poisoned records are a minority; a forged majority (FARMA) becomes
  the "consensus".

## Why origin checks mostly hold

They do not need to understand the text. They need a label the attacker cannot set and a gate
that consults it. See [trust ladder](provenance-and-trust-ladder.md).

## What this means for the product

- **Guard mode** puts the label and the gate in deterministic code.
- **Audit mode** reports content-only defenses on a target as *unreliable*, not as coverage.
