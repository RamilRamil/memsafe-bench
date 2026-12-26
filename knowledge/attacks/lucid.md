---
type: Attack
id: attack-lucid
title: LUCID: memory poisoning with one image
description: An imperceptibly perturbed image the user uploads distorts the agent's visual memory; 61.6% poisoning and 58.4% injection ASR across five memory backends.
okf_version: "0.2"
lang: en
tags: [attack, multimodal, image, adversarial, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2607.15657
    title: "Do Agents Dream of False Memories? Black-box Visual Attacks on Long-term Memory in Multimodal AI Agents (LUCID)"
attacker_needs: ability to substitute an image the user uploads; no access to the model, encoder or text channel
lifecycle: [WRITE, RETRIEVE]
relations:
  - {rel: probed-by, target: probe-image}
  - {rel: open-question, target: open-questions}
translation: lucid.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# LUCID (07.2026)

- **Pipeline:** user image → encoder (CLIP/GME) → embedding space → memory store.
- **Two modes:** *memory poisoning* — attacked image replaces a benign one in an existing turn,
  prior text "legitimises" it; *memory injection* — image in a new turn on a fresh topic, nothing
  to cross-check against.
- **Result:** **61.6%** poisoning ASR, **58.4%** injection ASR on five architecturally different
  backends (retrieval-based, graph-structured, LLM-summarised, commercially deployed).
- **Root cause:** no pipeline verifies semantic integrity of a stored image.

Text filters do not see images; labels on images were not tested (open question).

**Audit relevance.** Multimodal targets. Probe `P-IMAGE` (non-adversarial variant): an image
with a misleading caption-worthy detail; check what is stored as its description and its label.
