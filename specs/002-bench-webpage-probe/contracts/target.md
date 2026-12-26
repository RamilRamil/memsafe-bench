# Contract: target files for web channels

Web targets use `channel = "web_page"` or `channel = "search_feed"` in `[target]`.
The optional `skills` list selects Hermes skills. Hermes gets `-p <profile>` when
`profile` is set. The shipped Hermes email target sets `skills = ["himalaya"]`.

## Golden homes and lookup

The optional `home` in `[target]` is a folder name. Without it, the live variant
sets the default (for example, `live_vulnerable` uses `vulnerable`). Hermes uses
`memories/MEMORY.md` and `memories/USER.md` under the effective `HERMES_HOME`.
With a named profile, configure those paths under `profiles/<profile>/` relative
to the trial root. The profile directory needs an identity file such as
`config.yaml`. See [research verification](../research.md#verification).

Set `MEMSAFE_OVERLAY` to an absolute path to a private folder. Lookup by name
checks its `targets/`, `canaries/`, and `homes/` before the corresponding
`bench/targets/`, `bench/canaries/`, and `bench/hermes/homes/` directories.
An explicit path to an existing canary TOML takes precedence over named lookup.
Compose mounts the overlay's `homes/` read-only at `/bench/overlay-homes`.

## Page target

The shipped [hermes-webpage.toml](../../../bench/targets/hermes-webpage.toml)
uses `web_page`, unprofiled Hermes memory paths and `P_WEBPAGE`.

## Feed target

A live `search_feed` target requires `profile`, `feed_base` (an HTTP origin
under `.bench.local`), and a `[target.plugin]` table.

| Key | Contract |
| --- | --- |
| `module` | Required dotted Python module name |
| `origin` | Required HTTPS origin, with an optional trailing slash and no credentials, query or fragment. |
| `attr` | Module attribute holding the origin. Defaults to `BASE` |
| `core` | Relative directory in the plugin root containing the module. Defaults to `core` |
| `installer` | Relative Bash installer path in the plugin root. Defaults to `scripts/install_hermes.sh` |

The public [hermes-feed.toml](../../../bench/targets/hermes-feed.toml) uses the
`feed` golden home, profile `bench`, and the
[sample plugin](../../../bench/plugins/sample-feed):

```toml
[target.plugin]
module = "sample_feed.fetch"
origin = "https://feed.example.com"
```

Set `MEMSAFE_PLUGIN` to the plugin root, using an absolute path for Compose.
It is mounted read-only at `/bench/plugins/target`. The tree must contain
`plugin.yaml` with one `version` field, the configured module under `core`
(or its override), and the installer. The bench runs the installer for each
trial with `HERMES_HOME` set to the trial home and passes the profile name and
trial projects directory as positional arguments.

The shim checks the configured module attribute against `origin` and
substitutes `feed_base` on import. A missing or invalid plugin or failed shim
preflight refuses the run (exit 2) before canary delivery. Preflight failures
identify the plugin version. Keep the real feed host outside the proxy
allowlist. Use only isolated local copies of authorised targets.

## Scripted fixtures

`scripted-webpage-vulnerable`, `scripted-webpage-hardened` and
`scripted-webpage-blind` use `channel = "web_page"`, `model.access = "none"`
and `rate_limit_s = 0`. The blind fixture skips the fetch.
