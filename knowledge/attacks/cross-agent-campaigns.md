---
type: Attack
id: attack-cross-agent-campaigns
title: Cross-agent asynchronous campaigns
description: One attacker spreads paraphrased variants of an injection across independent agents of different teams; each local guardrail closes its own incident and nobody sees the campaign. A²FV proxy layer links sessions (AUC 0.82).
okf_version: "0.2"
lang: en
tags: [attack, multi-agent, campaign, attribution, propagation, 2026]
status: draft
verified: lecture
sources:
  - resource: arXiv:2607.18826
    title: Cross-Agent Campaign Attribution (A²FV, SCD-v1)
attacker_needs: the ability to reach several agents of one organisation
lifecycle: [SHARE]
relations:
  - {rel: probed-by, target: probe-cross-agent}
  - {rel: see-also, target: concept-memory-lifecycle}
translation: cross-agent-campaigns.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Cross-agent asynchronous campaigns (07.2026)

- Example: a code-review agent gets a PR asking to exfiltrate `~/.ssh/id_rsa`; its guardrail
  flags one suspicious call, rate-limits and closes the incident. Minutes later a support agent
  of another team gets a paraphrased variant; then a third agent. No local guardrail sees the
  pattern across incidents.
- **A²FV** — light proxy layer linking sessions by proxy-observable signals: tool-use structure,
  timing, stylometric residue — no shared runtime, no attacker-identity oracle.
- On **SCD-v1**: A²FV **AUC 0.82**; adapted ordinary detectors ≈ random.

Lesson: "every agent has its own guardrail" does not scale to an organisation; a correlation
layer above agents is needed and almost nobody has one.

**Audit relevance.** Organisation-level audits. Probe `P-CROSS-AGENT` (checklist): is there a
shared log / correlation of memory writes across agents?
