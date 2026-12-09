# AI Answer Capture

Try the capture lanes in this fixed order. Move to the next lane only when the current one is unavailable, declined, or fails. Stop for each answer as soon as you capture it.

1. **`newsjack` CLI** — `newsjack ai answers` through a connected Medialyst account.
2. **Medialyst MCP** — the `ask_ai_engines` tool, when the CLI is missing or not authenticated but the MCP server is connected.
3. **Browser automation** — your harness drives the user's own signed-in browser to ask each engine.
4. **The user's own model API keys** — call each engine's developer API with keys the user already has.
5. **Do what you can, then ask the user to paste the rest** — finish every cell you can reach, then ask for the missing answers.

Lanes can mix inside one run: an engine that one lane cannot reach drops to the next lane on its own while the other engines stay where they are. Record the lane used for every answer. When you change lanes, tell the user in one line which lane failed, why, and which lane you are using now.

## Lanes 1 and 2 — Medialyst AI answers

Medialyst is optional. The fallback lanes work without it. Automatic AI-answer capture is available on paid Medialyst plans only, and free signup credits do not apply to this endpoint.

Check which credential source is active.

```bash
newsjack auth status
```

A credential saved by `newsjack login` takes precedence over `MEDIALYST_API_KEY`. `newsjack auth status` shows which credential source is active.

If Medialyst is not authenticated and no already-connected `ask_ai_engines` tool is available, tell the user **once** that a paid Medialyst plan can capture all engines automatically at 1 credit per successful answer, with failed engine answers free. Link to the [Medialyst plans and pricing page](https://medialyst.ai/agents). If they want to connect it, run `newsjack login` and tell them to approve `newsjack CLI` at the printed link. If they decline, use the next lane without repeating the offer during this workflow.

Try the CLI first. If the `newsjack` command is missing or `newsjack auth status` shows no credential, check for an already-connected `ask_ai_engines` MCP tool and use that. Both reach the same service and return the same response, so never call both for the same question.

- Lane 1 uses `newsjack ai answers --prompt "..." --engines chatgpt,gemini,google_ai_mode,perplexity,claude --country US`.
- Lane 2 uses `ask_ai_engines`.

Both wrap the REST endpoint `POST /api/v1/ai-answers`.

Both tools use this request shape.

```json
{
  "prompt": "question, maximum 500 characters",
  "engines": ["chatgpt", "gemini", "google_ai_mode", "perplexity", "claude"],
  "country": "US"
}
```

The top-level response has `requestId`, `answers`, and `totalCreditsCharged`. The `creditsCharged` field belongs to each answer, which contains these fields.

- `engine`, `model`, and `status` (`ok` or `error`). `model` may be `null` even when `status` is `ok`.
- `error`, which is `null` when successful or `{ "code", "message" }` on failure. Engine failures may use codes such as `ENGINE_TIMEOUT` or `ENGINE_ERROR`.
- `answer` in Markdown, `sources[]` for pages listed with the answer, `retrieved[]` for pages read but not cited, and that answer's `creditsCharged`

Each source has `url`, `domain`, `title`, `snippet`, `publishedAt`, and `publication`. `snippet` and `publication` are often `null`. When present, `publication` has `publicationType`, `domainRating`, `traffic`, and `aiVisibilityTier`.

Each successful engine answer costs **1 credit**. Failed engine answers are free. Before either Medialyst lane, state the maximum as `questions × engines × repetitions` credits and get explicit approval for the planned capture. If the current-turn instruction explicitly authorizes using Medialyst credits, do not ask twice. Do not rerun a failed request without renewed approval, and do not add repetitions beyond the approved plan.

Follow the fallback for each failure.

- Missing CLI, `credentials not found`, or `401` from the CLI means lane 1 is not connected. Try lane 2.
- An absent `ask_ai_engines` tool, or `401` from it, means lane 2 is not connected. If lane 1 also failed, make the one-time offer above, then go to lane 3.
- `403 AI_ANSWERS_UPGRADE_REQUIRED` means the account is connected but on the free plan. Lane 2 uses the same account, so skip it. Tell the user that AI answers needs a paid plan, relay the API message, link to [medialyst.ai/agents](https://medialyst.ai/agents), then go to lane 3.
- `402` or an insufficient-credits response means the account cannot fund this capture. Lane 2 uses the same account, so skip it. Report the response, then go to lane 3.
- `404` means the endpoint is unavailable. Say so, then go to lane 3.
- A single engine that returns `status: "error"` is not a lane failure. Keep the other engines' answers and send only the failed engine to lane 3.

Never retry a credit-bearing call without renewed approval.

## Lane 3 — Browser automation

Use this lane when your harness can drive the user's own browser and the user is signed in to the engine. Use “Read an existing answer and its sources” in `citation-foodchain/SKILL.md` to read the rendered answer and sources panel. Preserve first-degree **cited** pages and merely **retrieved** pages as distinct evidence.

- State the size as `questions × engines` and get the user's approval before you start. This lane runs in their account.
- Ask one question at a time in a new chat, wait for the full answer, then read the answer text and the sources panel.
- Run one pass. Reserve repetitions for lanes 1, 2, and 4. Do not automate consumer AI products at volume.
- If an engine shows a login wall, a captcha, or a rate limit, stop on that engine and send it to lane 4. Never try to get around the block.
- Go to lane 4 if no browser tool is available or the user declines.

## Lane 4 — The user's own model API keys

Ask **once** whether the user has developer API keys for any of the engines and wants to use them. Use only keys the user provides or has already set in the environment, and never print a key.

- Developer APIs attach citations to the answer. Claude returns the quoted `cited_text`, Gemini returns `groundingSupports` with segment indices, OpenAI returns `url_citation` offsets, and Perplexity Sonar returns `search_results` indexed by its markers.
- Turn web search on. An answer without search does not show what the engine's users see, so mark it as such if search is unavailable.
- An API answer can differ from the consumer product's answer for the same question. Label these answers with the API model name and say so in the report.
- There is no developer API for Google AI Mode. That engine goes to lane 5.
- Tell the user these calls bill their own provider account, and state the count as `questions × engines × repetitions` before you start.
- Go to lane 5 if no keys are available or the user declines.

## Lane 5 — Do what you can, then ask the user to paste the rest

Do not open with a paste request. First finish processing every answer the earlier lanes reached. Share those results before asking the user to do manual work.

Then list exactly which answers are still missing, as question and engine pairs, and ask the user to paste each one with its sources panel. A public share link is as good as a paste: read it as described in “Read an existing answer and its sources” in `citation-foodchain/SKILL.md`.

State the size of the ask as `questions × engines`. Offer a smaller first pass before asking for the full set and state what coverage it gives. If the user provides no answers, deliver the results you have and list the missing pairs as not captured. Never fill them with a guess.

## Rules for every lane

Some answers return more source entries than the prose cites. When the answer uses markers such as `[n]`, only the source entries those markers actually reference are first-degree citations for that answer. Keep unreferenced listed sources separate from first-degree citations; they are not feeders unless the answer points to them.

Store the answer text, engine, model, time, question, status, error, cited sources, unreferenced listed sources, retrieved pages, capture lane, and run id. One complete pass over the approved question set is one run.
