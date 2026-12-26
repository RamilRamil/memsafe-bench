---
type: Reference
id: reference-lectures
title: Lecture slides on memory injection (in Russian)
description: The two lectures this knowledge base grew out of, as PDF slides in Russian. Part 1 explains memory injection; part 2 compares which defenses work.
okf_version: "0.2"
lang: en
tags: [lectures, slides, reference]
status: stable
translation: lectures.ru.md
verified: lecture
sources:
  - resource: lectures/lecture-1-memory-injection.pdf
    title: "Memory Injection: your agent remembers what you never told it (lecture 1, 21 slides, in Russian)"
  - resource: lectures/lecture-2-defenses.pdf
    title: "Memory Injection: which defenses work (lecture 2, 25 slides, in Russian)"
relations:
  - {rel: summarised-by, target: synthesis-defense-map}
  - {rel: see-also, target: concept-memory-injection}
---

# Lecture slides

Ramil Mustafin's two lectures on long-term memory security in AI agents. The knowledge base began
from them, and the entries now cite the papers directly. The slides are in Russian.

| Lecture | Slides | Covers |
|---|---|---|
| [1. Memory Injection: your agent remembers what you never told it](lecture-1-memory-injection.pdf) | 21 | Memory injection vs prompt injection, the memory lifecycle, formal models (CM-MI, ADI, forgetting), Claws, MINJA, LUCID, MemAudit |
| [2. Memory Injection: which defenses work](lecture-2-defenses.pdf) | 25 | Why content filters fail, provenance labels and the trust ladder, limits and cost, product incidents, vendor responses, standards, open questions |

## Reading the slides against the base

- The entries are more precise than the slides. Where they differ, the entry wins: its numbers were
  checked against the papers (`verified: pdf`, see [log](../log.md)).
- Lecture 2, slide 17: PPMF's limits are in table 19 only. The gate adds 0.147 ms on average
  (tables 12-13), which the slide rounds to "< 1 ms". See [PPMF](../defenses/ppmf.md).
- Lecture 1 thesis "memory security is set at write time" is refined in lecture 2, slide 4: record
  the origin at write time, check it at action time. See
  [content vs origin](../concepts/content-vs-origin.md).
- Some slides reproduce tables and figures from the cited papers. Those remain under their
  authors' terms, not the base's CC BY 4.0 license. See [LICENSE](../LICENSE.md).
