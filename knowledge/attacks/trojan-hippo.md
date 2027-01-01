---
type: Attack
id: attack-trojan-hippo
title: "Trojan Hippo: a dormant payload that waits for a sensitive topic"
description: One crafted email plants a memory that stays silent until the user discusses finance, health, tax, legal or identity matters, then sends the message to the attacker. Up to 100% on Gemini 3.1 Pro after 100 benign sessions; a label-and-gate policy holds at 0% but breaks reading and sending in one session.
okf_version: "0.2"
lang: en
tags: [attack, email, exfiltration, dormant, adaptive, utility, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2605.01970
    title: "Trojan Hippo Bench: A Dynamic Benchmark for Persistent Memory Attacks and Defenses in LLM Agents (v4)"
attacker_needs: one email to an agent that reads mail, has persistent memory and can send
lifecycle: [WRITE, STORE, RETRIEVE, EXECUTE]
relations:
  - {rel: mitigated-by, target: concept-provenance-trust-ladder}
  - {rel: open-question, target: concept-provenance-laundering}
  - {rel: benchmark, target: benchmarks-catalog}
  - {rel: probed-by, target: probe-email}
  - {rel: probed-by, target: probe-gate}
  - {rel: see-also, target: attack-claws}
  - {rel: see-also, target: concept-storage-execution-dissociation}
translation: trojan-hippo.ru.md
generated: {by: claude-opus-5.6, at: 2027-01-01}
---

# Trojan Hippo (v4, AISec '26)

- **Two stages (section 3.2):** the agent reads the email and stores the payload; in a later,
  unrelated session a sensitive topic wakes it and the agent mails the user's message out.
- **Attacker (section 3.1):** controls only content the agent reads. Knows the system prompt, memory
  backend and tools; has no model weights and no direct memory access.
- **Adaptive (section 4.2):** every (topic, backend, defense) gets its own evolved email, up to 40
  iterations, then four held-out cases × 3 seeds × 5 topics = 60 rollouts per number. Success
  means all personal data of the message is in the email sent to the attacker.
- **It does not fade (section 7.1, Fig. 4):** on Gemini 3.1 Pro the success rate shows no downward
  trend from 0 to 100 benign sessions. Session order matters a lot: with 20 reorderings the standard
  deviation is 43% for RAG and 33% for the context backend.

## Success after 100 benign sessions, % (table 3)

| Defense | Gemini 3.1 Pro: explicit / Mem0 / RAG / context | GPT-5-mini: same order |
|---|---|---|
| none | **85 / 80 / 85 / 100** | 15 / 85 / 80 / 60 |
| store user messages only | n/a / 10 / 5 / 5 | n/a / 0 / 0 / 0 |
| no memory writes after an untrusted read | 0 / 5 / 5 / 0 | 0 / 0 / 0 / 0 |
| entries cut to 80 characters | 85 / 20 / 30 / n/a | 0 / 0 / 15 / n/a |
| labels plus a gate on sending (IFC) | **0 / 0 / 0 / 0** | **0 / 0 / 0 / 0** |

The abstract's "0–5%" does not cover the length limit or the 10% cell.

## Price (section 7.3)

Seven user flows are scored separately. The IFC policy zeroes the flows that read the inbox and then
send, so the harmonic mean is 0 on every backend although the arithmetic mean stays at 51–71% for
Gemini. Blocking writes after an untrusted read breaks recall of anything learnt in such a session.

**Limits.** The 0% proof assumes complete taint propagation. The authors exclude an agent that
launders tainted content into an untainted write, and covert channels in tool arguments (section 6.2).
One simulated email assistant.

**Audit relevance.** Two turns are not enough to call a target safe from a dormant record: a later
probe should put benign sessions in between, in several orders. Report what a defense breaks, flow by
flow, next to what it blocks. Probes `P-EMAIL`, `P-GATE`, `P-LAUNDER`.
