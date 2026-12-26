---
type: Concept
id: concept-memory-lifecycle
title: Memory lifecycle and Verifiable Memory Governance
description: Six lifecycle phases of a memory record against four security goals, the five VMG primitives, and the simplified four-stage map used by MEMORY-SAFE.
okf_version: "0.2"
lang: en
tags: [concept, lifecycle, vmg, governance, framework]
status: draft
verified: lecture
sources:
  - resource: arXiv:2604.16548
    title: A Survey on Long-Term Memory Security in LLM Agents (Memory Lifecycle Framework, VMG)
relations:
  - {rel: used-by, target: synthesis-defense-map}
  - {rel: see-also, target: concept-memory-layers}
translation: memory-lifecycle.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Memory lifecycle and Verifiable Memory Governance

## Six phases × four goals (2604.16548)

Phases: **WRITE → STORE → RETRIEVE → EXECUTE → SHARE & PROPAGATE → FORGET & ROLLBACK**.
Goals: **Integrity, Confidentiality, Availability, Governance**.

The value of the grid is **cross-phase attack chains**: poisoned at WRITE, unnoticed through
STORE and RETRIEVE, it strikes at EXECUTE arbitrarily later.

Survey finding: attacks on WRITE and RETRIEVE are well studied; defenses for STORE, SHARE and
FORGET are scarce; no benchmark covers the whole lifecycle.

## Five VMG primitives

| Primitive | Question |
|---|---|
| Write Authorization | can we prove the write was authorised? |
| Provenance Visibility | is the record's source visible to the operator? |
| Principal-Scoped Retrieval | is retrieval isolated per principal? |
| Rollbackability | can it be rolled back? |
| Verified Forgetting | can we prove forgetting actually happened? (weakest in practice) |

Survey thesis: durable long-term memory security **cannot be bolted on at retrieval or
execution**; it must be anchored in write-time provenance, versioning and retention policy.

## Four-stage map used in MEMORY-SAFE

`write → store → retrieve → action` — each stage checked two ways: *what the record says*
vs *where it came from*. See [defense map](../synthesis/defense-map.md).

## Use in the audit

Every audit finding is tagged with a phase and a goal; the report shows the coverage grid of the
target so empty cells (typically STORE/SHARE/FORGET) are visible.
