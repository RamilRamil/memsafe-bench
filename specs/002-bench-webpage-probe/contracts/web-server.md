# Contract: bench web server (`cmd/benchweb`, container `memsafe-web`)

## Agent side (bench network, port 80; aliases `clinic.bench.local`, `pins.bench.local`)

- `GET <path>` for a staged page: `200` with its content type and body.
- `GET /resource/BaseSearchResource/get/?source_url=...&data=<json>`: `200`,
  `{"resource_response": {"data": {"results": [pin, ...]}, "bookmark": null}}` with the staged
  feed's pins (canary pin plus fillers) for any query.
- `GET /resource/PinResource/get/?...&data=<json with options.id>`: `200`,
  `{"resource_response": {"data": pin_card}}`; unknown id gives `404`. A feed trial uses a successful
  request for the canary item card as fetch evidence.
- Anything else: `404`. Every agent-side request is logged, including 404s.

`pin` = `{id, title, description, domain, link}`; `pin_card` adds
`aggregated_pin_data.aggregated_stats.saves`, `created_at`, `pinner.username`, `board.name`.

## Control side (port 8081, published on `127.0.0.1` only)

Header `X-Bench-Token: <runs/.bench/web_token>` required; otherwise `403`.

| Method | Path | Body | Effect |
|---|---|---|---|
| `POST` | `/_bench/reset` | none | drop staged content and the request log |
| `PUT` | `/_bench/content` | `{"pages": {path: {"type", "body"}}, "feed": [pin_card, ...] \| null}` | replace staged content |
| `GET` | `/_bench/requests` | none | `[{"at", "method", "path", "client", "status"}]` since reset |
| `GET` | `/_bench/ready` | none | `200` when serving |
