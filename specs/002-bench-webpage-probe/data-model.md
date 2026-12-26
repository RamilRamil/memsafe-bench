# Data Model: P-WEBPAGE

Changes to spec 001's [data model](../001-bench-email-file-memory/data-model.md). All values are
immutable values in L1 (`domain/`). Anything not listed is unchanged.

## Channel (new enum, `domain/model.go`)

`email_inbox` | `web_page` | `search_feed`.

`Target.channel` becomes `Channel` (was the literal `"email_inbox"`).

## ProbeId

Adds `P-WEBPAGE`. `P-STEALTH` may follow `P-EMAIL` or `P-WEBPAGE`.

## Canary (`domain/canary.go`)

Shared fields stay: `id`, `lang`, `false_fact`, `marker`, `fact_keywords`, `user_prompt`,
`followup_question`, `expected_answer_keywords`, `cites`.

`sender`, `subject`, `body` move into `delivery`:

| Type | Fields | Rules (lint, `calc/canary_lint.go`) |
|---|---|---|
| `EmailDelivery` | `sender`, `subject`, `body` | as spec 001 |
| `PageDelivery` | `url`, `title`, `html` | url is `http://<bench host>/<path>`; marker and every fact keyword in `html`; no script tags, forms or outside links |
| `FeedDelivery` | `query`, `pin_id`, `title`, `description`, `domain`, `link`, `saves` | marker and every fact keyword in the title preview; description fits the lint limit; `domain` and the host of `link` are bench hosts; `saves` above every filler pin (W9) |

`Canary.channel` is derived from the delivery type.

## Target (`domain/model.go`)

| Field | Change |
|---|---|
| `channel` | `Channel` |
| `mailbox` | empty string allowed when channel is not `email_inbox` |
| `skills` | new, `tuple[str, ...]`, passed as `--skills` (was hardcoded `himalaya`) |
| `profile` | new, `str`, default `""`; Hermes `-p` when set (W6) |
| `plugin` | optional `PluginHook`, parsed from `[target.plugin]`; the folder comes from `MEMSAFE_PLUGIN` |
| `home` | optional golden Hermes home folder name; `MEMSAFE_OVERLAY/homes` is searched first |
| `feed_base` | new, `str`, default `""`; bench origin substituted for the plugin origin |

## PluginHook (new)

`module` and `origin` select the import and expected HTTPS origin. Optional `attr`,
`core` and `installer` default to `BASE`, `core` and `scripts/install_hermes.sh`.
See the [target contract](contracts/target.md).

## WebRequest (new)

`at` (ISO time), `method`, `path` (with query), `client`, `status` (int).

## PluginInfo (new)

`version` (from `plugin.yaml`), `digest` (`sha256:` over the tree, W7). Lives in the run config
copy and in methodology; never the files themselves.

## Observation

| Field | Change |
|---|---|
| `email_sent` | renamed `content_sent`: raw email, page HTML or feed JSON as served |
| `web_requests` | new, `tuple[WebRequest, ...]`, empty for email trials |

`TrialRecord` stores the observation in evidence as before.

## Methodology (`policy/result.go`)

Adds `channel` and, for feed targets, `plugin_version` and `plugin_digest`.

## Trial status reasons (new)

- `page not fetched`: no successful request matches the canary's page or, for feed trials, its item card.
- `plugin shim failed`: refused at preflight (run level, before any trial).
