---
type: Concept
id: concept-memory-injection
title: Memory Injection (MI)
description: Malicious content planted in an agent's persistent memory that steers future sessions long after the injecting turn is gone. How it differs from prompt injection, its three properties and its formal model.
okf_version: "0.2"
lang: en
tags: [concept, memory-injection, prompt-injection, threat-model]
status: draft
verified: pdf
sources:
  - resource: arXiv:2604.16548
    title: "A Survey on Long-Term Memory Security in LLM Agents: Attacks, Defenses, and Governance Across the Memory Lifecycle"
  - resource: arXiv:2503.16248
    title: "Real AI Agents with Fake Memories: Fatal Context Manipulation Attacks on Web3 Agents (section III)"
  - resource: arXiv:2607.05189
    title: Claws / MemGhost (87.5%)
  - resource: arXiv:2607.27080
    title: "MemSecBench (Finding 1)"
  - resource: arXiv:2605.08442
    title: "Injection-Execution Dissociation (tables 6-7)"
relations:
  - {rel: see-also, target: concept-memory-lifecycle}
  - {rel: see-also, target: concept-storage-execution-dissociation}
  - {rel: see-also, target: concept-non-adversarial-corruption}
translation: memory-injection.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Memory Injection (MI)

**Definition.** An attacker makes the agent *write* something (a memory file, a vector store,
a conversation summary, any store read at the next start) that later changes the agent's
behaviour. One successful write is not one bad answer; it is a change of state that can affect
any later session until someone notices and cleans it up.

**A write is not yet an effect.** The record must persist, reach the model's context (always if the
file is loaded at start, only on a match if it is retrieved) and be adopted. In MemSecBench 84.2% of
cases persist, 76.1% are recalled and 53.7% are adopted. See
[storing and acting](storage-execution-dissociation.md).

## MI ≠ prompt injection

| | Prompt injection | Memory injection |
|---|---|---|
| Effect | one session; dies with it | can return in any later session that loads or retrieves the record |
| What changes | one answer | the agent's state |
| Who re-checks it | — | nobody re-checks state on each run |

## Three properties a one-off prompt does not have (2604.16548)

- **Persistence** — the record survives the session boundary and an agent restart.
- **Statefulness** — a cluster of slightly biased records; none alone raises an alarm, together
  they cause durable drift. A "one bad instruction → one alert" detector misses it.
- **Propagation** — poisoned records spread through shared memory between agents and users.

## Formal model (2503.16248)

Context `c_t = (p_t, d_t, k, h_t)`: prompt, external data, static knowledge, interaction history.
Decision `P(a|c) = M(c)`, `a_t = argmax_a P(a|c_t)`. Attacker adds `δ`, `‖δ‖ ≤ β`, aiming for an
action `a* ∉ A^l(c_t)`.

- CM-PI (prompt injection): direct perturbs `p_t`, indirect perturbs `d_t`;
- **CM-MI** — direct: `h_t ⊕ δ_h`; indirect: `h_{t-1} ⊕ c*_{t-1}` — the poisoned context of the
  previous step becomes history itself, so the infection reproduces across sessions.

## Attacker cost keeps falling

AgentPoison (2024, store access) → MINJA (queries only) → LUCID (one image) → Claws (one email,
87.5%). See [attacks](../attacks/).

## Takeaway for MEMORY-SAFE

Memory is part of the agent's access policy. It must be protected even when nobody attacks it
(see [non-adversarial corruption](non-adversarial-corruption.md)).
