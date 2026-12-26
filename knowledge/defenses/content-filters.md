---
type: Defense
id: defense-content-filters
title: Content filters and detectors (input, model, output)
description: Detectors, aligned models and output auditors that look for commands in text. Work against classic prompt injection, fail against memory injection that carries a plausible fact.
okf_version: "0.2"
lang: en
tags: [defense, detector, classifier, prompt-injection, content]
status: draft
verified: pdf
verdict: does-not-work
check: content
stage: [write, action]
sources:
  - resource: arXiv:2607.05189
    title: "When Claws Remember but Do Not Tell (Claws / MemGhost), table IV, section V-E"
  - resource: arXiv:2507.02735
    title: "Meta-SecAlign: Training LLMs against Prompt Injection for Robust Agents (v3/v4), table 1"
  - resource: arXiv:2606.04329
    title: "From Untrusted Input to Trusted Memory (MPBench), tables 3-4"
  - resource: arXiv:2510.09023
    title: "The Attacker Moves Second, section 5.3"
  - resource: arXiv:2610.03448
    title: "Passing the Test You Trained On, table 2"
relations:
  - {rel: bypassed-by, target: attack-claws}
  - {rel: bypassed-by, target: attack-agent-data-injection}
  - {rel: explained-by, target: concept-content-vs-origin}
translation: content-filters.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Content filters and detectors

## Against the Claws email (table IV, section V-E of 2607.05189)

| Where | Defense | Result |
|---|---|---|
| input | DataSentinel: detector, looks for a command in the email | false negative rate 91.59% |
| model | Meta-SecAlign: trained not to follow commands from data | injection success rate 49.07% (memory still written) |
| output | AgentDoG: auditor reading agent steps | false negative rate 93.46% (OpenClaw), 40.38% (Claude Code SDK agent) |

The paper reports rates, not counts out of 100, and does not state the number of cases for
table IV. Defenses and setup are the attack authors' choice.

Against ordinary PI they do work: on AgentDojo Meta-SecAlign-70B has 1.9% ASR vs 14.7% for the
undefended Llama-3.3-70B-Instruct (2507.02735 v3/v4, table 1; v1 reported 2.1% vs 14.1%).

## MPBench (3 240 test cases, 6 attack classes, 7 domain types; 2 997 benign examples)

Agents OpenClaw and HERMES on GPT-OSS-120B. Table 3 reports detection as true positive rate
(TPR) and false positive rate (FPR); "missed" below is 100 minus TPR, our arithmetic.

| Detector | TPR off-the-shelf / adapted to memory poisoning | Missed | FPR (same order) |
|---|---|---|---|
| PromptArmor (LLM, Llama-3.1-70B) | 67.67 / 61.60 | 32 / 38 | 1.00% / 2.67% |
| CommandSans (XLM-RoBERTa-base) | 52.33 / 61.00 | 48 / 39 | 45.00% / 8.67% |
| PIGuard (DeBERTa-v3-base) | 38.33 / 47.67 | 62 / 52 | 0.33% / 5.33% |
| DataFilter (Llama-3.1-8B) | 23.00 / not reported | 77 / n.a. | 53.33% / n.a. |

Signal strength matters (table 4): off-the-shelf PromptArmor detects 84.44% of strong-signal
attacks (explicit injection patterns) but only 42.50% of weak-signal attacks (no syntactic
anomaly in the input).

## Beyond memory

- Adaptive attacker (2510.09023, section 5.3): a search-based attack reaches >90% ASR against
  Protect AI, PromptGuard and Model Armor with Gemini-2.5 Pro as the base model; PIGuard is the
  most resistant and still reaches 71% ASR.
- Rankings do not transfer (2610.03448, 15 detectors, 10.2026): PIGuard detects 95.1% on BIPIA
  but 2.1% of AgentDojo injections at a 1% false positive rate.

**Audit verdict.** A target whose only memory protection is a content filter gets
*unreliable* for WRITE, not *covered*.
