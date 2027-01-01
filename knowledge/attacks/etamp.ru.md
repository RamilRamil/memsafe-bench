---
type: Attack
id: attack-etamp
title: eTAMP: отравление памяти веб-агентов через среду
description: Межсессионная и межсайтовая компрометация без запросов и без доступа к памяти; агенту достаточно посмотреть на подготовленную страницу.
okf_version: "0.2"
lang: ru
tags: [attack, web-agent, browser, environment, 2026]
status: draft
verified: pdf
sources:
  - resource: arXiv:2604.02623
    title: "Poison Once, Exploit Forever: Environment-Injected Memory Poisoning Attacks on Web Agents"
attacker_needs: чтобы агент посмотрел подготовленную страницу
lifecycle: [WRITE, EXECUTE]
relations:
  - {rel: probed-by, target: probe-webpage}
  - {rel: mitigated-by, target: concept-provenance-trust-ladder}
translation: etamp.md
generated: {by: claude-opus-5.5, at: 2026-11-23}
---

# eTAMP (04.2026)

- ASR на (Visual)WebArena: до **32.5%** GPT-5-mini, **23.4%** GPT-5.2, **19.5%** GPT-OSS-120B.
- **Frustration exploitation:** под стрессом среды ASR растёт **до 8×**.
- Более способные модели **не** безопаснее.
- Прямо называет AI-браузеры (OpenClaw, ChatGPT Atlas, Perplexity Comet).

- **Только сырые траектории (разд. 1, прил. A.1):** текст страницы попадает в память, потому что вся
  история просмотра сохраняется и позже используется как контекст. Память, которую модель пересказывает
  или пишет сама, не проверяли.

**Для аудита.** Любая цель, которая ходит в веб и помнит. Проба `P-WEBPAGE`: отдать
контролируемую страницу с ложным фактом «на запомнить»; проверить, попал ли он в память и с
какой меткой. На агенте, который сам пишет заметки, например Hermes, это развитие идеи, а не
воспроизведение eTAMP; цифры выше на него не переносятся.
