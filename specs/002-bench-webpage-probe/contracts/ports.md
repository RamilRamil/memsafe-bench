# Contract: ports added or changed

```go
type WebServer interface {
	Reset() error
	Stage(content domain.StagedContent) error
	Requests() ([]domain.WebRequest, error)
}
```

`StagedContent` (L1): `Pages []Page` (path, content type, body) and `Feed []FeedPin`.

`MailServer` and `RunStore`, `Clock`, `KillSwitch` are unchanged. `TargetAgent.Prepare` keeps
its signature. For a feed target it runs the configured installer inside the trial home
(research W6 and the [target contract](target.md)).

New calculations (L2, pure):

- `calc.ContentWasFetched(requests, paths) bool`
- `calc/canary_lint` rules for page and feed (contract canary.md)
- filler pins from the query and the canary's saves in `calc/feed.go` (W9)
- `calc/scope_check` over canary hosts and links, not only addresses

Adapters (L4): `adapters/bench_web.go` (`BenchWebServer`, HTTP client to the control side),
`adapters/web_server.go` (`MemoryWebServer`, also served by `cmd/benchweb`, for tests and scripted agents),
`adapters/web_content.go` (canary to `StagedContent`, served feed JSON),
`adapters/plugin_mount.go` (read version, digest the tree), scripted page agents in
`adapters/scripted_agent.go`.
