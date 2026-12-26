---
type: Standard
id: standard-mitre-atlas
title: MITRE ATLAS — agent memory as a persistence technique
description: ATLAS 2026.10 lists memory as a separate technique (AML.T0080.000, tactic Persistence, maturity Realized) with mitigations M0030 and M0031.
okf_version: "0.2"
lang: en
tags: [standard, mitre, atlas, persistence]
status: draft
verified: lecture
version_seen: "2026.10"
sources:
  - resource: https://atlas.mitre.org/
    title: MITRE ATLAS 2026.10 (AML.T0080.000, M0030, M0031; technique and mitigation ids not yet re-checked on the site)
relations:
  - {rel: see-also, target: concept-provenance-trust-ladder}
translation: mitre-atlas.ru.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# MITRE ATLAS (2026.10)

- Memory is a separate technique, already seen in real attacks: **AML.T0080.000**, Persistence, Realized.
- **Mitigations:** limit tools when working on untrusted data; harden memory — permissions,
  source, rollback (M0030, M0031; **TODO:** confirm which ID maps to which measure).
- **What to take into account:** for important actions, user confirmation — this is the gate
  from provenance defenses.

**Use in audit.** Tag findings with ATLAS technique / mitigation IDs for threat-intel-minded clients.
