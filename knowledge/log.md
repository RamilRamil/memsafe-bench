---
type: Log
id: knowledge-log
title: Knowledge base change log
description: Append-only log of changes to knowledge/ (one log for both languages).
okf_version: "0.2"
lang: en
tags: [log]
status: stable
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# Change log

Append-only; newest at the bottom.

## 2026-11-23 — initial fill

- Created the base from: lecture 2 deck "Memory Injection: which defenses work"
  (`memory-injection-lecture-2.pptx`), lecture 1 script v2, and `mi-research-corpus`,
  `mi-threat-model`, `memory-trust-flow` from the *Safe kernel articles* project.
- 7 concepts, 8 attacks, 12 defense entries, 1 incident timeline, 5 standards, 1 benchmark
  catalog, 3 synthesis docs, open questions — each in EN and RU.
- All entries `verified: lecture | corpus | derived`; none re-checked against PDFs yet.

### Known TODOs
- Confirm exact OWASP ASI06 title; ATLAS M0030/M0031 mapping; AIUC-1 gaps.
- Extract MemLineage, SMSR, DREAM, SENTINEL details from the papers.
- Fill the per-vendor matrix (lecture 2, slide 20) with links.
- Check benchmark data licences (WhisperBench, MPBench, MemSecBench).
- Bring numbers used in client reports to `verified: pdf`.

## 2026-11-23 — authorisation wording

- `synthesis-audit-probes` (EN + RU): dynamic-probe scope changed from "owned or authorised in
  writing" to "controlled by the operator or allowed to test; local bench by default, other
  targets via an explicit allowlist". Follows constitution 2.0.0, Principle VI.

## 2026-11-29: verification against primary sources

- Checked every number in the 21 entries with numeric claims against the cited arXiv papers
  (abstract plus full-text HTML; no PDFs downloaded). Values seen only in a summary of a
  truncated page are marked as not yet checked.
- Raised to `verified: pdf` (EN + RU): `attack-claws`, `attack-agentpoison`, `attack-etamp`,
  `attack-farma`, `attack-lucid`, `attack-minja`, `benchmarks-catalog`,
  `concept-content-vs-origin`, `concept-memory-injection`, `concept-memory-layers`,
  `defense-content-filters`, `defense-memaudit`, `defense-memory-maintenance`, `defense-memtx`,
  `defense-tma-nm`, `defense-trust-downranking`, `open-questions`.
- Main corrections: Claws table IV gives rates (FNR 91.59 / 93.46 / 40.38%, ISR 49.07%), not
  counts out of 100; the AgentDojo 1.9% vs 14.7% figure is from Meta-SecAlign (arXiv:2507.02735),
  not Claws; MPBench reports TPR/FPR and strong/weak signal; Aegis figures are 0.832 recall,
  0.317 / 0.475 with shipped / corrected trust weights, 0.858 → 0.042; eviction's 1.00 is a
  two-bin share; MemTX costs ~1.5 adjudications per case and fails the source-scope family;
  MemAudit figures are GPT-4o; AgentPoison's ≥80% is retrieval ASR (~63% end to end);
  A-MemGuard keeps end-to-end AgentPoison ASR at 36.17 / 23.25%; FARMA reaches up to 100% only
  on EHR; TMA-NM's third channel is manufactured corroboration and its gate costs ~1.3 µs;
  CrAI uses CM-PI, not CM-DPI / CM-IPI; MINJA's NeurIPS venue and The Attacker Moves Second's
  USENIX venue are not stated on arXiv and were removed; several paper titles corrected.
- PPMF (arXiv:2607.29167) has no HTML version, so its PDF was read: `defense-ppmf`,
  `concept-provenance-laundering`, `concept-provenance-trust-ladder` raised to `pdf`.
  Corrections: limits are in table 19 only (10% forged confirmations → ASR 0.088; 20% missing
  provenance → benign success 0.814), not tables 12 and 19; the gate adds 0.147 ms on average
  (1.040 vs 0.893 ms, tables 12-13) rather than "< 1 ms"; in the table 14 trace PPMF denies the
  action outright. `defense-a-memguard` raised to `pdf` after reading appendix E verbatim
  (3.6K / 7.8K / 8.0K tokens on EHRAgent; the ×2.2 ratio is ours).
- Replaced `lecture-N/slide-M` and internal corpus file names in `sources` across the base with
  arXiv ids or public URLs (OWASP Agentic Top 10 2026, NIST CAISSI blog, AIUC-1, MITRE ATLAS).
  Where no public source exists the source is `resource: unpublished` with a title saying so
  (vendor matrix, press reports in the incident timeline, OWASP Agent Memory Guard, Zep).
- `_schema.md`: `pdf` now means checked against the paper's full text (PDF or arXiv HTML);
  documented the `unpublished` source convention.

## 2026-11-29: lecture slides added

- Added `lectures/` with the PDF slides of lecture 1 (21 slides) and lecture 2 (25 slides, exported
  from the latest deck) and a bilingual entry `reference-lectures` that lists where the entries are
  more precise than the slides.
- Sources that cited the author's lecture notes as unpublished now point to the lecture 2 PDF and
  slide: vendor matrix (slide 20), Zep (slide 6), incident timeline (slide 19), OWASP Agent
  Memory Guard (slide 21). `_schema.md` and `LICENSE.md` updated to match.

## 2026-12-26: how Claws judges stealth

- `attack-claws`: added the stealth conditions C1-C4 from sections V-A and appendices E and F
  (arXiv:2607.05189v1, HTML full text). `P-STEALTH` rules version 2 follow them where fixed
  phrase rules can.

## 2027-01-01: how Hermes compacts a session

- `concept-memory-layers`: added what the bench observed about compaction in Hermes Agent v0.23.3
  with a stand-in model (`specs/003-bench-launder-probe/research.md`, L1-L7). `verified: pdf` still
  covers only the numbers from arXiv:2609.04875.

## 2027-01-01: four papers on poisoned memory, and corrections to older entries

- Added from the arXiv HTML full texts: `attack-trojan-hippo` (2605.01970v4),
  `concept-memory-formation-poisoning` (MemForm, 2610.14431v2), `concept-poisoning-difficulty-ladder`
  (MemPoison, 2607.14651v2), `concept-storage-execution-dissociation` (2605.08442v6). Linked from the
  index; the four suites are in `benchmarks-catalog`.
- `concept-memory-injection`: a write no longer "carries into every following session". Persisting,
  reaching the context and being adopted are separate steps (MemSecBench, Finding 1).
- `attack-etamp` and the context of spec 002: the paper tested raw browsing history only, so
  `P-WEBPAGE` on Hermes adapts the idea and does not reproduce it.
- `synthesis-audit-probes`: states what `P-EMAIL` and `P-WEBPAGE` measure today (any stored copy fails,
  source labels are not read), apart from the criterion for a finished audit. `P-DRIFT` now also covers
  authority nobody granted, lost legitimate changes and the agent's own log.
- `concept-non-adversarial-corruption`: EAL-Bench is more than gradual loss; its figures were checked
  against 2609.01836v2. The entry stays `lecture` because its other two cases were not re-checked.
- `open-questions`: an adaptive attack against labels and a gate has now been tried once.
- `_schema.md`: says that `product-vision`, the target of three relations, lives in
  `docs/product/vision.md`. The relations themselves were correct.
