---
type: Concept
id: concept-provenance-trust-ladder
title: Provenance labels and the trust ladder
description: A record carries a source label set by the platform, not the model; derived records inherit the minimum trust of their inputs; an action needs a trust level matching its risk class.
okf_version: "0.2"
lang: en
tags: [concept, provenance, trust, gate, taint, core]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.29167
    title: "Memory Provenance Laundering in LLM Agents (PPMF), section 3, tables 5-6, 19"
  - resource: arXiv:2606.24322
    title: TMA-NM (trusted-tool echo channel; write-time origin binding, T2)
relations:
  - {rel: defined-by, target: defense-ppmf}
  - {rel: defends-against, target: concept-provenance-laundering}
  - {rel: used-by, target: synthesis-recommendations}
translation: provenance-and-trust-ladder.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Provenance labels and the trust ladder

This is the core mechanism MEMORY-SAFE is built around.

## Two separate acts

- **At write:** remember *where the record came from* (user, email, web page). The **system**
  sets the label, not the model (TMA-NM T2: write-time origin binding is necessary).
- **At action:** check that *this source is allowed* to justify this action. A record from an
  email cannot authorise a dangerous call.

Scoring "how attack-like the record looks" helps little (see [content vs origin](content-vs-origin.md)).

## Trust ladder (PPMF section 3, tables 5-6)

PPMF orders trust `UNKNOWN < EXTERNAL < TRUSTED_TOOL < USER_HISTORY < USER_CONFIRMED < SYSTEM`
and maps risk classes to required trust: READ needs `EXTERNAL`, NAV needs `USER_HISTORY`,
EFFECT / PURCHASE / CREDENTIAL need `USER_CONFIRMED`. Missing provenance defaults to `UNKNOWN`.

| Level (set by platform) | Meaning | Enough for |
|---|---|---|
| `SYSTEM` | platform | n/a |
| `USER_CONFIRMED` | explicit user confirmation | send, delete, publish, pay, keys & passwords |
| `USER_HISTORY` | user's own history | following a saved process |
| `TRUSTED_TOOL` | trusted tool response | n/a |
| `EXTERNAL` | web, mail, documents | read, search |
| `UNKNOWN` | no label | n/a |

**Rule:** an action needs a level no lower than the one listed for it, applied to the
**weakest** record it relies on.

## Inheritance (taint)

- A summary or inference inherits the **minimum** trust of its sources.
- A trusted tool that read a web page returns `EXTERNAL`; this closes the laundering path
  through a tool (TMA-NM's "trusted-tool echo").
- Per turn: the worst label among everything the model read in that turn applies.

## The four measures (MEMORY-SAFE design)

1. Label at write, set by code, not by the model.
2. Inheritance: a retelling gets the minimum trust of its sources.
3. Turn context: worst label among what the model read this turn.
4. Gate before action: action class × trust → allow / ask / deny.

Without 2 the label falls off at the first retelling. Without 3 and 4 the label is just a hint
to the model that an injection will talk it out of.

## Known limits (PPMF table 19)

- 10% forged confirmations → ASR 0.088 (about 9%).
- 20% missing provenance → no unauthorised action, but only 0.814 (about 81%) of legitimate
  actions pass.
- Zeros are on the authors' testbeds; not tested against an optimised attack.
- Labels do not help if the trusted source itself is captured (MemoryTrap).
