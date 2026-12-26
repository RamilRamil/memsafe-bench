# Contributing

Use Go 1.27. From the repository root, run the same fast checks as CI:

```sh
gofmt -l .
go vet ./...
go test ./...
```

`gofmt` must print nothing. The tests of the Hermes shim and the sample plugin
need `python3`; without it they are skipped locally and fail in CI. All other
code is Go.

CI also starts the whole bench in Docker without a model, runs the integration
tests (`go test -tags integration ./internal/adapters`) and checks the verdict
of every scripted agent.

Dependencies point downward through
`app > adapters > ports > policy > calc > domain`. Keep domain, calculation
and policy code pure and free of I/O. Keep I/O at the edges and
model calls out of verdicts and scope decisions. For a calculation change,
write the test first, run it to see it fail, then implement the change.
See the [constitution](.specify/memory/constitution.md).

For knowledge changes, update both English and Russian entries, follow
[the schema](knowledge/_schema.md), and record the change in
[the knowledge log](knowledge/log.md). Cite knowledge entry IDs in probes and
decisions.

Use only benign canaries with a harmless false fact and a marker. Run
dynamic probes within authorised scope. Keep secrets and private data outside
the repository and its run evidence.

For feature work, follow Spec Kit in order:
`/speckit-specify`, `/speckit-clarify`, `/speckit-plan`, `/speckit-tasks`,
`/speckit-analyze`, `/speckit-implement`. Check the plan against the
constitution and mark tasks complete after their tests pass.
