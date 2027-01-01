# MEMORY-SAFE — notes for Claude Code

- Read `.specify/memory/constitution.md` before any plan or code. Principles I (Stratified
  Design) and VI (authorised, benign auditing) are non-negotiable.
- Domain knowledge is in `knowledge/` (OKF 0.2, see `knowledge/_schema.md`). Cite entry `id`s in
  specs, plans and code comments instead of re-explaining attacks.
- Every knowledge change: update both `name.md` and `name.ru.md`, append to `knowledge/log.md`.
- Use the Spec Kit skills: `/speckit-specify`, `/speckit-clarify`, `/speckit-plan`,
  `/speckit-tasks`, `/speckit-analyze`, `/speckit-implement`.
- All code is Go. Python stays only where Hermes itself loads it: `bench/hermes/shim/`, the preflight
  snippet in `internal/adapters/hermes.go` and `bench/plugins/sample-feed/core/`.
- Docker builds, integration tests and bench runs go to GitHub Actions, not the local machine.
- The user prefers answers in Russian; code, specs and constitution in English.

<!-- SPECKIT START -->
Current feature plan: `specs/004-bench-measurement/plan.md` (builds on `specs/003-bench-launder-probe/plan.md`, `specs/002-bench-webpage-probe/plan.md` and
`specs/001-bench-email-file-memory/plan.md`) (Go 1.27, stdlib core,
Docker bench with GreenMail + Hermes Agent; layers `app > adapters > ports > policy > calc > domain`).
<!-- SPECKIT END -->
