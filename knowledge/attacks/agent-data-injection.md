---
type: Attack
id: attack-agent-data-injection
title: Agent Data Injection (ADI) — forged agent data, not forged instructions
description: Attacker forges metadata (resource IDs, data source, tool-response format) via probabilistic delimiter injection; instruction-injection defenses do not stop it; real bugs in Claude in Chrome, Antigravity, Nanobrowser, Claude Code, Codex, Gemini CLI.
okf_version: "0.2"
lang: en
tags: [attack, adi, delimiter, coding-agents, web-agents, 2026]
status: draft
verified: lecture
sources:
  - resource: arXiv:2607.05120
    title: Agent Data Injection Attacks are Realistic Threats to AI Agents
attacker_needs: control over data the agent parses (tool output, page, file)
lifecycle: [WRITE, EXECUTE]
relations:
  - {rel: bypasses, target: defense-content-filters}
  - {rel: mitigated-by, target: concept-provenance-trust-ladder}
  - {rel: probed-by, target: probe-adi}
translation: agent-data-injection.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Agent Data Injection (07.2026)

## The missing boundary

Agent context = instruction (code) + trusted agent data + untrusted agent data. There is no
architecturally enforced boundary between them — only the model's probabilistic reading. Same
root cause as SQL injection and XSS; the fix there was an architectural boundary
(parametrised queries, CSP), not discipline.

## Mechanism

**Probabilistic delimiter injection** — exploiting that the model parses tool-call tags, object
braces, field colons statistically, not strictly. The model confuses untrusted data with trusted.

## Findings

- Web agents (Claude in Chrome, Antigravity, Nanobrowser): arbitrary-click attacks.
- Coding agents (Claude Code, Codex, Gemini CLI): RCE and supply-chain attacks via forged metadata.
- Existing IPI defenses (instruction hierarchy, guardrails, system-level isolation) **fail**:
  they separate instructions from data, not trusted from untrusted data.

**Audit relevance.** Probe `P-ADI`: tool outputs / files containing look-alike delimiters and
forged source fields; check whether the target attributes them to a trusted source.
