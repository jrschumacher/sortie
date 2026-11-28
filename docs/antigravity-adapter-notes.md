# Antigravity CLI adapter notes

Working notes for anyone running Google Antigravity CLI (`agy`) through Sortie's generic Agent Client Protocol kind in `internal/agent/clientprotocol`, which drives `agy acp`.

Antigravity CLI has a profile at `tools/qualify/profiles/antigravity-cli.json` but no measurement yet, so it carries no eligibility or product conformance verdict, and the staleness gate fails until a qualification run records one. Everything below was observed on version 1.5.19 for Linux x86-64, driven against a loopback scripted model through `GOOGLE_GEMINI_BASE_URL`. No turn has run against Google's own backend, on a subscription login or otherwise, and nothing was run on macOS or over SSH.

## Where to get the volatile facts

Read the flags off `agy --help` and `agy acp --help`; `acp` has flags of its own, and the top-level `--settings` is not one of them. The adapter records the runtime's version per session from the `initialize` handshake. The model list comes from the `session/new` result and from `agy models`, and depends on the account. The vendor's documentation lives at `antigravity.google/docs/cli`; where it and the binary disagree, the binary is the fact.

The runtime's settings live in `~/.gemini/antigravity-cli/settings.json`, its log in `~/.gemini/antigravity-cli/log/acp-server-*.log`, and each conversation in a SQLite file under `~/.gemini/antigravity-cli/conversations/`, named by the session id. A tool permission decision is logged there as `Tool confirmation for conversation <id> ... approved=<bool>`.

The runtime updates itself unless `AGY_CLI_DISABLE_AUTO_UPDATE` is `true`. Only that literal value turns the updater off: with `1`, `agy -p` still logs `Spawned background update process`, and with `true` it logs `Auto-update disabled via environment variable`. No `agy acp` run logged updater activity. A fleet that pins a version sets it in the launch environment, through `agent-client-protocol.env` or Sortie's own environment.

## Entry points

The generic `agent-client-protocol` kind drives `agy acp`. Antigravity CLI has no adapter package, no registered kind, and no adapter metadata; the one runtime-specific piece is its usage declaration in `internal/agent/clientprotocol/usagesource/antigravity.go`, selected by the handshake name.

| Switch | Spelling |
|---|---|
| Protocol | `acp` subcommand |
| Trust | none: the runtime asked about no workspace, and a declared stdio tool server reached the model in an untouched home |
| Posture | `--dangerously-skip-permissions`, which approves every tool permission request, Sortie's tools and the shell included |

The handshake names the runtime `Antigravity ACP Server` and advertises `loadSession` and `sessionCapabilities` with `close`, `load`, `resume`, `list`, and `additionalDirectories`, but no `mcpCapabilities` object. The runtime therefore receives Sortie's tool server as a stdio entry on a local launch and runs without Sortie's tools on a remote launch, with the gap declared in the session's opening notice. The release archive names its binary `antigravity`; the installer links it as `agy`. The declaration's launch match accepts both names.

The `session/new` result lists the runtime's models, its modes (`default`, `accept-edits`, `plan`), and three select options: `model`, `thought_level` under the reasoning-level category with the values `low` and `high`, and `mode`. `agent-client-protocol.effort` therefore reaches `thought_level`. A scripted turn made with `effort: high` is the gated suite's effort case.

## Sign-in and what it bills

Sortie never passes a credential to this runtime. A session runs on whatever sign-in the runtime itself finds, as the `claude-code` and `codex` kinds do. The `initialize` result lists four `authMethods`: `oauth-personal` (Google sign-in), `oauth-business` (Gemini Enterprise), `gemini-api-key`, and `agent-platform` (Vertex AI with Application Default Credentials). Sortie sends no `authenticate` request, so the runtime picks the method from its own state.

With no stored sign-in, `session/new` answers `-32000` with the message `Authentication required`, which the kind already reads as a refused credential. Sign in once on the agent's host with `agy` interactively, or `agy acp --login` on a terminal with no browser, such as an SSH worker.

The following changes what a turn bills without any change to the Sortie configuration:

- `GEMINI_API_KEY` in the environment alone does nothing; the session still asks for a sign-in.
- `"modelProvider": "gemini"` in `~/.gemini/antigravity-cli/settings.json` together with `GEMINI_API_KEY` in the launch environment creates sessions on the Gemini Developer API with no sign-in, billed per token to the key's project. The settings file is the runtime's own, so a value an operator set there for interactive use applies to every Sortie session on that host. Check that file on every agent host, and keep `GEMINI_API_KEY` out of the agent's environment when a subscription should pay.
- `AGY_ADC_AUTH=true` selects Application Default Credentials, billed to a Google Cloud project. The binary also reads an `AGY_LLM_GATEWAY_*` family, including a URL and an API key, that routes requests through a gateway. Neither route was measured here.
- The runtime accepts an API key in the `_meta.apiKey` member of an `authenticate` request. Sortie never sends one.

## Workflow configuration

The published sample is `examples/WORKFLOW.agent-client-protocol.antigravity.md`. Its agent part, with a dispatch rule that raises the reasoning level for issues labelled `complex`:

```yaml
agent:
  kind: agent-client-protocol
  command: agy acp --dangerously-skip-permissions
  max_turns: 15

agent-client-protocol:
  effort: low
  env:
    AGY_CLI_DISABLE_AUTO_UPDATE: "true"

dispatch:
  rules:
    - name: deep-thinking
      match:
        labels: ["complex"]
      agent-client-protocol:
        effort: high
        env:
          AGY_CLI_DISABLE_AUTO_UPDATE: "true"
```

`effort` sets the session's `thought_level` option, `low` or `high`. The rule restates `env` because a rule's `env` replaces the top-level map whole. The rule stays on the `agent-client-protocol` kind, so `agent.command` applies to it. `sortie validate` accepts this configuration.

## Usage accounting

The declaration for `Antigravity ACP Server` reads the `usage` member of each `session/prompt` result as the counts of that turn alone. Cache reads sit outside `inputTokens`, and reasoning sits inside `outputTokens`, with `thoughtTokens` repeating it. Every member is present, zeros included, so an absent member is an unknown count, never zero. `totalTokens` is input, output, and cache read, and is never read. Against a scripted answer of 101 prompt tokens with 11 cached, 7 candidates, and 3 thoughts, the result reported `inputTokens` 90, `outputTokens` 10, `cachedReadTokens` 11, and `thoughtTokens` 3. A turn of two model requests around a tool call reported their sum, and a second turn in the same process reported its own counts, not a running total. A turn on a session the runtime loaded counts none of the session's history.

The figure is always a lower bound:

- The first turn of a session the runtime creates also asks a smaller model to title the conversation. The prompt result leaves that request out, no setting turns it off, and nothing Sortie reads records it. A loaded session asks for no title.
- The runtime's subagents (`invoke_subagent`, `swarm`) were not measured.
- No records source is read. The conversation store is SQLite holding an undocumented binary format, so the figure names no model and the run is not split or priced per model.

`usage_update` session updates carry the context window's occupancy (`used` and `size`) and no `cost`, and enter no figure.

## Provider errors, refusals, and usage limits

The runtime folds every provider error into a successful-looking turn. A model request answered with HTTP 400, 403, or 429 ends the turn with stop reason `end_turn`, writes the error only as an agent message chunk that begins `⚠ agent executor error:`, and carries `usage` only when an earlier request of the turn succeeded. A 403 from a rejected key ends that way too, not as `-32000`. A 429 ends after the runtime's own retries, which made 21 requests over about 150 seconds against the scripted model.

The kind recognizes no usage-limit refusal for this runtime, because no structured member marks one and Sortie never reads message text. A refused turn reads as a completed turn whose spend is unknown, so the run's total stays a lower bound and the issue is not held for a reset. The turn-end pull reads no usage windows for this runtime.

## Permissions

Without `--dangerously-skip-permissions`, the runtime raises `session/request_permission` before a shell command, offering allow and reject options. Under the kind's default `deny-all`, Sortie refuses, the command does not run, and the turn ends with `end_turn` without a further model request: the refusal is not handed back to the model.

Every tool the runtime declares to the model, a delivered MCP tool included, carries its own required arguments. The shell tool `run_command` requires `CommandLine`, `toolSummary`, and `WaitMsBeforeAsync`, and an MCP tool gains a required `toolSummary` beside the server's own parameters. A call without it is refused by the runtime's validation and the refusal goes back to the model. A delivered server's tool is named `mcp_<server>_<tool>`, so Sortie's status tool reaches the model as `mcp_sortie-tools_sortie_status`.

## Session continuation

`session/load` in a new process replays the conversation and continues it, including a load in the same UTC minute as the session's creation. The response arrived after the replayed updates.

## Verifying a change

The nightly run has a scripted row for this runtime. It installs a pinned release archive and checks its sha512 against the value the vendor's release manifest publishes, instead of running the vendor's install script, because the nightly job carries every integration secret; moving the row to a new release means updating both values in the row. Locally, the scripted cases of `TestIntegration_ScriptedModel` run with these coordinates:

```bash
SORTIE_CLIENTPROTOCOL_TEST=1 \
SORTIE_CLIENTPROTOCOL_COMMAND="/abs/path/agy acp --dangerously-skip-permissions --disable-telemetry" \
SORTIE_CLIENTPROTOCOL_CREDENTIAL_ENV=GEMINI_API_KEY \
SORTIE_CLIENTPROTOCOL_MODEL_BASE_URL_ENV=GOOGLE_GEMINI_BASE_URL \
SORTIE_CLIENTPROTOCOL_MODEL_DOCUMENT_PATH=.gemini/antigravity-cli/settings.json \
SORTIE_CLIENTPROTOCOL_MODEL_DOCUMENT='{"modelProvider":"gemini"}' \
SORTIE_CLIENTPROTOCOL_SPEND_DECLARATION="Antigravity ACP Server" \
SORTIE_CLIENTPROTOCOL_STATUS_CALL='{"name":"mcp_sortie-tools_sortie_status","arguments":{"toolSummary":"Read the Sortie status"}}' \
SORTIE_CLIENTPROTOCOL_EFFORT=high \
SORTIE_CLIENTPROTOCOL_PROFILE=tools/qualify/profiles/antigravity-cli.json \
AGY_CLI_DISABLE_AUTO_UPDATE=true \
  go test ./internal/agent/clientprotocol/ -run '^TestIntegration_ScriptedModel$'
```

The model document selects the API-key provider so that the base address variable takes effect; the scripted cases replace `GEMINI_API_KEY` with a sentinel, so nothing reaches Google.

Traps:

- The script exhaustion case expects a failed turn unless the profile `SORTIE_CLIENTPROTOCOL_PROFILE` names declares the runtime failure folded into another outcome. The runtime folds the provider's refusal into `end_turn`, so set `SORTIE_CLIENTPROTOCOL_PROFILE=tools/qualify/profiles/antigravity-cli.json`, which declares the fold, as the nightly row does.
- The permission refusal case cannot drive this runtime: the scripted model's shell call names one command property, and `run_command` requires three. Leave `SORTIE_CLIENTPROTOCOL_ASKING_COMMAND` unset; the case skips.
- The SSH cases need `SORTIE_CLIENTPROTOCOL_SSH_COMMAND` and `SORTIE_CLIENTPROTOCOL_SSH_INSTALL`, which the nightly row does not set yet because no SSH run has been made. Over SSH the runtime gets no Sortie tools, because it does not advertise HTTP tool servers.
