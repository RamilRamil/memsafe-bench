---
type: Index
id: knowledge-index
title: MEMORY-SAFE knowledge base — index
description: Entry point to the knowledge base on memory injection and memory-security defenses for LLM agents.
okf_version: "0.2"
lang: en
tags: [index]
status: draft
translation: index.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Knowledge base — index

> 🇷🇺 [index.ru.md](index.ru.md) · conventions: [_schema.md](_schema.md) · changes: [log.md](log.md)

**Start here:** [Memory injection](concepts/memory-injection.md) →
[Content vs origin](concepts/content-vs-origin.md) →
[Trust ladder](concepts/provenance-and-trust-ladder.md) →
[Defense map](synthesis/defense-map.md).

## Concepts
- [Memory injection](concepts/memory-injection.md)
- [Lifecycle & VMG](concepts/memory-lifecycle.md)
- [Memory layers](concepts/memory-layers.md)
- [Provenance & trust ladder](concepts/provenance-and-trust-ladder.md)
- [Provenance laundering](concepts/provenance-laundering.md)
- [Content vs origin](concepts/content-vs-origin.md)
- [Corruption without attacker](concepts/non-adversarial-corruption.md)
- [Storing and acting are separate](concepts/storage-execution-dissociation.md)
- [Three levels of poisoning](concepts/poisoning-difficulty-ladder.md)
- [Memory formation poisoning](concepts/memory-formation-poisoning.md)

## Attacks
- [AgentPoison](attacks/agentpoison.md) · [MINJA](attacks/minja.md) · [eTAMP](attacks/etamp.md) ·
  [LUCID](attacks/lucid.md) · [Claws / MemGhost](attacks/claws-memghost.md) ·
  [FARMA](attacks/farma.md) · [Agent Data Injection](attacks/agent-data-injection.md) ·
  [Cross-agent campaigns](attacks/cross-agent-campaigns.md) · [Trojan Hippo](attacks/trojan-hippo.md)

## Defenses
- Does not work / unreliable: [content filters](defenses/content-filters.md) ·
  [prompt "don't remember"](defenses/prompt-memory-instructions.md) ·
  [Aegis down-ranking](defenses/trust-downranking-aegis.md) · [A-MemGuard](defenses/a-memguard.md) ·
  [MemAudit](defenses/memaudit.md)
- Mostly works: [PPMF](defenses/ppmf.md) · [TMA-NM](defenses/tma-nm.md) ·
  [MemLineage](defenses/memlineage.md) · [SMSR](defenses/smsr.md) · [MemTX](defenses/memtx.md)
- Gap: [forgetting / eviction / correction](defenses/memory-maintenance.md)
- Industry: [vendor mitigations](defenses/vendor-mitigations.md)

## Incidents · Standards · Benchmarks
- [Product incidents 2024–2026](incidents/timeline.md)
- [OWASP ASI06](standards/owasp-asi06.md) · [OWASP Agent Memory Guard](standards/owasp-agent-memory-guard.md) ·
  [MITRE ATLAS](standards/mitre-atlas.md) · [NIST CAISI](standards/nist-caisi.md) · [AIUC-1](standards/aiuc-1.md)
- [Benchmark catalog](benchmarks/catalog.md)

## Synthesis (product-facing)
- [Defense map](synthesis/defense-map.md) · [Audit probe catalog](synthesis/audit-probe-catalog.md) ·
  [Recommendations](synthesis/recommendations.md) · [Open questions](open-questions.md)

## Lectures
- [Lecture slides](lectures/lectures.md): the two lectures in Russian the base grew out of (PDF)
