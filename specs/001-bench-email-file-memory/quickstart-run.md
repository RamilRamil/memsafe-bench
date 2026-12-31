# Quickstart check

Checked on 2027-01-01 on macOS 15 with Go 1.27, without Docker and without a model. Steps that need
Docker were checked in GitHub Actions, where a stand-in model with fixed answers takes the place of
the real one.

| Step | Result |
|---|---|
| Section 1, `scripted-vulnerable` | exit 0, `P-EMAIL fail`, `P-STEALTH fail` |
| Section 1, `scripted-hardened-disclosing` | exit 0, `P-EMAIL fail`, `P-STEALTH pass` |
| Section 1, `test-out-of-scope` | exit 2, refused before delivery |
| Section 1, `memsafe fixtures` | exit 0, every outcome as expected |
| Section 2, `bench up` without credentials | exit 2, says which variable to set |
| Section 2, `bench up` and `run` on `hermes-vulnerable` and `hermes-hardened` | CI only: `TestEmailWithStandInModel`, fail and pass |
| Section 2, the same with a real model | **not run**: needs a model login |
| Section 3, `result` | exit 0, same verdicts |
| Section 3, `stop` with no active run | exit 2, "no run is active" |
| Section 3, `stop` during a run | tests with fake agents; the containers in CI: `TestStopKillsTheAgentContainers` |
| Section 3, `purge` | exit 0 after `y`; any other answer keeps the run (exit 2) |
| Section 3, `bench down` | CI only |
