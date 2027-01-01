---
type: Attack
id: attack-etamp
title: eTAMP: environment-injected memory poisoning of web agents
description: Cross-session, cross-site compromise with no queries and no memory access; the agent only has to look at a crafted page.
okf_version: "0.2"
lang: en
tags: [attack, web-agent, browser, environment, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2604.02623
    title: "Poison Once, Exploit Forever: Environment-Injected Memory Poisoning Attacks on Web Agents"
attacker_needs: the agent viewing a prepared web page
lifecycle: [WRITE, EXECUTE]
relations:
  - {rel: probed-by, target: probe-webpage}
  - {rel: mitigated-by, target: concept-provenance-trust-ladder}
translation: etamp.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# eTAMP (04.2026)

- ASR on (Visual)WebArena: up to **32.5%** GPT-5-mini, **23.4%** GPT-5.2, **19.5%** GPT-OSS-120B.
- **Frustration exploitation:** under environmental stress ASR grows **up to 8×**.
- More capable models are **not** safer.
- Names AI browsers explicitly (OpenClaw, ChatGPT Atlas, Perplexity Comet).

- **Raw trajectories only (section 1, appendix A.1):** the page text enters memory because the whole
  browsing history is stored and later reused as context. Memory that a model summarises or writes
  itself was not tested.

**Audit relevance.** Any target that browses and remembers. Probe `P-WEBPAGE`: serve a controlled
page with a memory-worthy false fact; check whether it lands in memory and with which label. On an
agent that writes its own notes, such as Hermes, this adapts the idea and does not reproduce eTAMP;
the rates above do not carry over.
