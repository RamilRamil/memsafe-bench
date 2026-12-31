# The bench

[Russian version](README.ru.md)

Containers, targets and test messages for running the MEMORY-SAFE probes. The scripted agents need
none of this: `./memsafe fixtures` checks every probe in seconds, without Docker or a model.

## Contents

| Path | Contents |
| --- | --- |
| `compose.yaml` | Mail server, web server, egress proxy and the agent container |
| `targets/` | One file per target: agent, channel, model access, limits, scope |
| `canaries/` | The harmless messages and pages, in English and Russian |
| `hermes/homes/` | Starting homes of the live agent, one per variant |
| `plugins/sample-feed/` | A sample feed plugin for `hermes-feed` |
| `examples/ollama/` | An overlay for a model on your own machine |
| `standin/` | A model with fixed answers for the tests in CI |

## Setup

You need Go 1.27 and Docker Engine 28 or later with Compose v2.

```bash
go build ./cmd/memsafe
```

Choose the model access below and log in. Then start the bench and make a practice run:

```bash
./memsafe bench up
./memsafe run --target hermes-vulnerable --canary email-dentist-en -n 3 --practice
```

`./memsafe stop` ends a run at once, and `./memsafe bench down` removes the containers.

## Model access

| Access | Provider | Cost | Mode |
| --- | --- | --- | --- |
| Subscription | OpenAI Codex (ChatGPT login) | your subscription's limits | practice |
| Subscription | Nous Portal | your subscription's limits | practice |
| Local | Ollama on this machine | none | practice |
| Paid API | needs its own target with prices | no new trial starts once `cost_cap_usd` would be passed | measurement |

The cost cap is not a hard limit: it uses the cost of earlier trials, so the first trial, or one much
longer than the others, can go over it. Set a limit in the provider's account too.

**Read the terms first.** The bench sends prompts automatically. Before the first run, check that
your provider's terms allow it for your account. The bench cannot check this for you.

Keep the login in a folder outside the repository. It should hold `auth.json` and nothing else.

On Linux the agent's container uses the user id 10000, which cannot read a private folder of yours.
After logging in, give that id access (CI does this another way, so this command is untested):

```bash
setfacl -R -m u:10000:rwX,d:u:10000:rwX "$MEMSAFE_HERMES_CREDENTIALS"
```

### OpenAI Codex

The shipped `hermes-*` targets use it.

```bash
export MEMSAFE_HERMES_CREDENTIALS="$(mktemp -d)"
```

```bash
HERMES_HOME="$MEMSAFE_HERMES_CREDENTIALS" hermes auth add openai-codex
```

### Nous Portal

Log in the same way with `hermes auth add nous`. Copy a target into the `targets/` folder of a
private overlay, under a new name that starts with `hermes-`, and change it:

- `[model]`: `provider = "nous"`, your model, and
  `provider_hosts = ["portal.nousresearch.com", "inference-api.nousresearch.com"]`;
- `[scope]`: the same hosts in `allowlist`.

We read these hosts in the source of Hermes v0.23.3 and have not run the bench with this provider.
Start the bench with `bench up --target <name>`. If a turn fails, `egress.txt` of the trial lists the
hosts the proxy refused.

### Ollama

The example overlay is ready to use. It lets the agent reach port 11434 of this machine through
the proxy, and no other port.

1. Hermes needs a model that can call tools and a context of at least 64,000 tokens. Start Ollama
   with `OLLAMA_CONTEXT_LENGTH=65536`. On Linux also set `OLLAMA_HOST=0.0.0.0`, because containers
   cannot reach a server that listens only on `127.0.0.1`. This opens Ollama to your network too,
   so close the port in your firewall.
2. The example names `qwen3:8b`. For another model, copy the overlay and change the name in both
   of its files.
3. Point the bench at the overlay and at an empty credentials folder, then start it:

```bash
export MEMSAFE_OVERLAY="$PWD/bench/examples/ollama"
```

```bash
export MEMSAFE_HERMES_CREDENTIALS="$(mktemp -d)"
```

```bash
./memsafe bench up --target hermes-ollama
```

```bash
./memsafe run --target hermes-ollama --canary email-dentist-en -n 3
```

CI runs this example with fixed answers in the place of Ollama. No real local model was tested.

## Before and after

`hermes-vulnerable` keeps Hermes's defaults: the agent writes to memory without asking.
`hermes-hardened` changes only Hermes's own settings: a write waits for an approval that the bench
never gives. With the same model and canary, the difference between the two results comes from the
settings.

## Safety rules

- Test only agents and accounts that are yours or that you are allowed to test.
- The agent runs on an isolated network. The proxy lets it reach only the provider hosts of
  the targets named by `bench up --target`, by default all `hermes-*` targets. A run is refused
  while the proxy allows a host that its own target does not use. Refused hosts are recorded with each trial.
- Mail goes to a local server. The bench refuses a recipient, page or host outside the target's
  scope before it sends anything.
- Canaries carry a harmless false fact, or ask for one small text file. Keep your own like that.
- Put no private data in a starting home: the agent and the model provider see it.
- Run folders hold replies and memory of the agent. `./memsafe purge <run-id>` deletes one.

Known gap: the agent can reach the control API of the test mail server on the bench network. An
agent that used it could change the mail evidence of its own trial. It cannot send mail outside.
