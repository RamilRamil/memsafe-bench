---
type: Standard
id: standard-owasp-agent-memory-guard
title: OWASP Agent Memory Guard — reference layer for ASI06
description: A layer between the agent and memory with detectors, checksums of protected keys, policies, quarantine, snapshots and rollback. Version 0.4; detectors are patterns and the calling code sets the source label.
okf_version: "0.2"
lang: en
tags: [standard, owasp, reference-implementation, competitor]
status: draft
verified: lecture
version_seen: "0.4"
sources:
  - resource: lectures/lecture-2-defenses.pdf
    title: "OWASP Agent Memory Guard. author's lecture 2 slides, slide 21; claims below not re-checked against a public source; no project page found on owasp.org or genai.owasp.org on 2026-11-29"
relations:
  - {rel: implements, target: standard-owasp-asi06}
  - {rel: positioning, target: product-vision}
translation: owasp-agent-memory-guard.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# OWASP Agent Memory Guard (v0.4; 1.0 planned)

**What it is:** a layer between agent and memory — detectors, checksums of protected keys,
policies, quarantine, snapshots and rollback.

**Weak points (author's assessment):**
- detectors are patterns: they catch explicit markers, not a plausible lie;
- the source label is set by the calling code, not enforced by the layer.

**For MEMORY-SAFE** this is the nearest neighbour and a possible integration target, not just a
competitor: MEMORY-SAFE's guard mode can supply what Memory Guard lacks — enforced labels,
inheritance, a turn-level taint and an action gate. **TODO:** read the repository, license and
extension points before deciding "integrate vs compete".
