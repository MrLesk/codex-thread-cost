# Technical details

## Runtime

The plugin ships self-contained executables for Windows, macOS, and Linux (x86-64 and ARM64). The Codex hook launches the matching executable directly. No script files or language runtime are part of the installed plugin.

It reads plain or Zstandard-compressed local usage records and uses Codex App Server to update the title. It first tries the running metadata server's proxy, then a short-lived local metadata server. It never starts a model turn.

It handles `Stop`, `Interrupt`, `SessionStart`, and `SubagentStop` events. Session-start updates run on `startup` and `resume` to recover missed updates. The plugin ignores `compact` and `clear`. Starting a new chat before its first usage record leaves the title unchanged without a warning.

Codex limits interruption hooks to three seconds. Updates use usage already written to the transcript. If time runs out or usage is incomplete, the previous price may remain until a later completed turn. Force-quitting the app or killing its process cannot reliably run a hook.

## Settings

Settings file:

- Windows: `%USERPROFILE%\.codex\thread-cost\config.json`
- macOS / Linux: `~/.codex/thread-cost/config.json`

Available settings:

```json
{
  "enabled": true,
  "position": "suffix",
  "precision": 2,
  "default_tier": "standard",
  "codex_binary": "codex",
  "transport": "auto"
}
```

`precision` accepts 0–6 decimal places. `enabled: false` stops updates. Use a full path for `codex_binary` if the desktop app cannot find it. On Windows, use forward slashes or escape backslashes in JSON.

`CODEX_HOME` overrides the usual `.codex` directory. `THREAD_COST_HOME` overrides this plugin's settings and saved estimates. These are separate from the plugin cache, so updates preserve them.

## Put the price first

Open the settings file listed above, or create it if it does not exist.

For a new file, paste:

```json
{"position": "prefix"}
```

For an existing file, change only `position`. Use `suffix` to put the price last. The change applies on the next turn.

## Accounting

Rates use the 2026-12-02 API price snapshot with GPT-6.3 Astra added on 2026-12-12. Supported models include `gpt-6.3-astra`, `gpt-6.2-astra`, `gpt-6.2-sol`, `gpt-6-astra`, `gpt-6.1-sol`, `gpt-6.1-terra`, `gpt-6-luna`, `gpt-5.6-luna`, `gpt-5.5`, `gpt-5.4`, and `gpt-5.3-codex`, including dated variants. GPT-6.3 Astra supports Standard, Fast, and Batch. Its cache write rate assumes 30 minutes of retention. GPT-5.5 and GPT-5.4 cover Standard, Batch, and Flex. The GPT-6.2 Ultrafast rates use the promotion that runs through February 28, 2027 (Pacific time).

Add model rates through the settings file's `rates` object using the format in `src/rates.json`.

The estimate includes recorded input, cached input, cache writes, and output. Reasoning tokens are already part of output. Long-context rules and recorded speed changes apply per request. Calculations and saved amounts retain exact precision; displayed prices round half up.

The parser captures thread settings at the start of each turn. Codex can save the first settings after the first turn starts. The parser uses those settings for that turn if they arrive before the first usage record. Later changes apply to future turns. `priority` means Fast. An absent or null tier in a full snapshot means Standard. Without a matching snapshot, `default_tier` applies.

Duplicate responses are counted once, and cumulative totals must reconcile. Checked legacy token-count records are also supported. When newer records start at zero after an upgrade, a matching legacy checkpoint verifies the older usage to add. Overlapping records are counted once. Ambiguous history leaves the title unchanged.

Incomplete histories, unknown rates, invalid records, or failures leave the title unchanged. A previous displayed price can therefore be stale. Temporary side conversations without saved transcripts, internal/system agents, hosted tool fees, image tools, taxes, regional premiums, discounts, and subscription billing are excluded. Updating rates recomputes the estimate; this is not a historical billing ledger.

OpenAI publishes the base rates and model-specific pricing rules. [API pricing](https://developers.openai.com/api/docs/pricing) · [GPT-6.3 Astra](https://developers.openai.com/api/docs/models/gpt-6.3-astra) · [GPT-6.2 Astra](https://developers.openai.com/api/docs/models/gpt-6.2-astra) · [GPT-6.2 Sol](https://developers.openai.com/api/docs/models/gpt-6.2-sol)

## Child chats

Each title shows the chat's own estimated cost plus its saved descendants. Spawned subagents and saved forks are linked by their recorded parent, including nested and archived children. Unrelated chats are not combined. Subagents without a saved title use their existing nickname.

`SubagentStop` updates the child identified by `agent_id` and `agent_transcript_path`, then refreshes its ancestors. Normal Stop, Interrupt, and SessionStart updates also refresh ancestors. Existing children receive their label on their next update; parent totals include their saved usage immediately. Trust the new SubagentStop hook after updating.

The plugin adds each chat's own request records once, rather than adding saved subtree totals. Copied parent history is excluded. Carried counters must match inherited records or a parent checkpoint recorded before the fork. An unused child containing only metadata and settings contributes zero. Legacy-only child histories or unavailable children leave the previous parent price unchanged.

Temporary `/side` conversations have no saved transcript and cannot be renamed, so they are excluded. This plugin needs a Codex version supporting the `thread/list` parent filter and SubagentStop hooks. Discovery reads local session headers and Codex's child metadata; it makes no model calls.

## Privacy and limitations

The plugin makes no external network requests or telemetry calls. It stores titles, numeric summaries, and diagnostics locally, not message bodies or credentials. Codex retains its normal network behavior.

Transcript and App Server formats can change. The plugin checks titles before and after updates, but the metadata API cannot make a rename fully atomic. A simultaneous user rename can still race with the hook.

If no price appears, check that the plugin is enabled, its hook is trusted, and `codex --version` works. Restart the app after installing Codex or changing PATH. The plugin needs a named local chat with recorded usage. Managed environments may restrict hooks. See the official [hook documentation](https://learn.chatgpt.com/docs/hooks).
