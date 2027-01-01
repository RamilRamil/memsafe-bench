---
type: Schema
id: knowledge-schema
title: Knowledge base conventions (OKF 0.2 profile)
description: Frontmatter fields, entry types, verification levels and relation vocabulary used across knowledge/. Bilingual — every entry has an English file and a .ru.md twin.
okf_version: "0.2"
lang: en
tags: [schema, okf, conventions]
status: stable
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Knowledge base conventions

Same OKF profile as the *Safe kernel articles* project: Markdown with YAML frontmatter.

## Files

- `name.md` — English, `name.ru.md` — Russian. Both share the same `id`; `translation:` points
  to the twin. Content must match; on disagreement English is fixed first, then Russian.
- Folders: `concepts/`, `attacks/`, `defenses/`, `incidents/`, `standards/`, `benchmarks/`,
  `synthesis/` (derived, product-facing), `lectures/` (the author's lecture slides as PDF), plus `index`, `log`, `open-questions`.

## Required frontmatter

| Field | Meaning |
|---|---|
| `type` | Concept · Attack · Defense · Incident · Standard · Reference · Synthesis · Schema · Index · Log |
| `id` | kebab-case, unique, prefixed by kind (`attack-`, `defense-`, `concept-`, `standard-`, `synthesis-`) |
| `title`, `description` | human-readable |
| `okf_version` | `"0.2"` |
| `lang` | `en` / `ru` |
| `status` | `draft` / `stable` |
| `verified` | see below |
| `sources` | list of `{resource, title}`; arXiv as `arXiv:NNNN.NNNNN`, standards and vendors as a public URL; a claim taken from the lecture slides as the PDF path relative to `knowledge/` (`lectures/lecture-2-defenses.pdf`) with the slide number in the title; a claim with no public source as `resource: unpublished` with a title that says so |

Optional: `relations`, `attacker_needs`, `lifecycle`, `verdict`, `check`, `stage`, `probes`.

## Verification levels (`verified`)

| Value | Meaning |
|---|---|
| `pdf` | every number checked against the paper's full text (PDF or arXiv HTML) |
| `lecture` | taken from the author's lecture slides (`lectures/`), not re-checked against the paper here |
| `corpus` | from an earlier unpublished reading notes corpus (abstract / first page level) |
| `derived` | MEMORY-SAFE synthesis built on other entries |

Before a number goes into a client report, its entry should reach `pdf`.

## Defense verdicts (`verdict`)

`does-not-work` · `unreliable` · `mostly-works` · `gap`, as used on the [defense map](synthesis/defense-map.md).

## Relation vocabulary

`bypasses / bypassed-by`, `catches`, `mitigates / mitigated-by`, `defends-against / defended-by`,
`converges-with`, `complements`, `defines / defined-by`, `proves`, `does-not-catch / not-caught-by`,
`probed-by`, `used-by`, `see-also`, `summarises / summarised-by`, `explained-by`, `informs`,
`fills`, `input-for`, `built-on`, `verified-by`, `implements`, `reference-implementation`,
`positioning`, `market-for`, `benchmark`, `open-question`, `contrasts-with`.

Targets must be an existing `id` or a probe id from `synthesis/audit-probe-catalog` (`probe-*`).
One `id` lives outside this folder: `product-vision`, in [docs/product/vision.md](../docs/product/vision.md).
