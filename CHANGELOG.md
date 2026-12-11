# Changelog

## Unreleased

**Release after the backend deploy.** Tag this release only once the Erghi backend
with the reports fixes is live. Against an older API the report filters below are
ignored server-side, so a filtered answer would quietly cover the whole workspace.

- Report tools (`get_report_summary`, `get_first_response_distribution`,
  `get_report_breakdown`, `export_report_csv`) take `agentId`, `teamId`, `widgetId`
  and `channel`. `list_csat_responses` takes `agentId` and `teamId` and refuses
  `widgetId` and `channel`, which that endpoint ignores.
- `get_report_summary` describes the new fields: `resolvedByAi`, `resolvedByHuman`,
  `handoffs`, SLA met and breached, first response split by person and AI, and
  `previousPeriod`. The distribution has `labels` and `bucketBounds`; a breakdown by
  agent or team has an `unassigned` row; `get_ai_cost_usage` has `replies`.
- `list_whatsapp_templates` needs `manage_inbox_settings` (a `chat:read` key always got 403).
- Confirm rules: `publish_help_article` and the help-article sync actions need
  `confirm=true` (docs now say so); `set_auto_labels` needs it when the list drops a
  current rule or is empty.
- `export_report_csv` takes `rating` for `kind=csat`. The CSV exports say they stop at
  10,000 rows, start with a NOTE line when the API reports `X-Truncated`, and a
  response over 1 MiB fails with advice to narrow the date range.
- Insight `outcome` accepts `ResolvedByAi` as well as `resolved_by_ai`.
- `sync_whatsapp_templates` says it overwrites local templates with Meta's copy.
- https refusals show only the scheme and host, never a path or query.
- `get_setup_checklist` marks the dashboard's four steps with `onDashboard`.
- README: running the container against a local API (`--network host`).
- New `search_erghi_help` and `read_erghi_help_page`: search and read Erghi's public help
  at docs.erghi.ai (Help, Product and Developers sections). Offered to every key (they
  read public pages only), marked open-world, https only, no credentials sent, no
  redirects off docs.erghi.ai, 1 MiB page cap, one-hour cache.
- New `disconnect_social_connection` (`configure_ai`, needs `confirm=true`): disconnects a
  Facebook or Instagram account. Call `get_social_disconnect_preview` first.
- `docs/COVERAGE.md`: every API route an API key can call, its scope and the tool that
  uses it (225 of 238), and why the other 13 are not exposed (Meta sign-in popups, the
  reply-engine runtime, one legacy duplicate route).
- A tool may now set `OpenWorldHint` itself; `add` no longer overwrites it.
- Errors follow the API's error envelope (`{ error, message, code, errors?, ...extras }`):
  the client branches on `code` and shows the `error`/`message` sentence. Tool errors now
  list per-field validation messages (`errors`), say how long to wait on a 429
  (`retryAfter` or the `Retry-After` header), and show the `correlationId` of a 500.
  The older shapes still parse, so this works against the current production API and
  the normalised one: a code in `error`, upper-case billing codes (now lower-cased, e.g.
  `conversation_limit_reached`), `human_name` (read as `humanName`), ProblemDetails,
  plain-text and empty bodies.
- The token exchange reads the OAuth error shape (`error` = OAuth code, sentence in
  `error_description`/`message`), so a failed exchange shows `invalid_request: The
  request body is not valid JSON.` instead of the code twice.
- A 403 gets the "missing scope" hint only for scope codes (`scope_required`,
  `insufficient_scope`, `forbidden`, a code-less 403, ...) and names the `requiredScope`
  when the API sends it; `plan_*` codes get a plan-upgrade hint instead, and other
  specific 403s (`api_key_not_allowed`, ...) no hint.
- "This Erghi server doesn't support ... yet" and the social comment "not found" are
  now detected from any generic 404 (empty body, or the envelope's stock `not_found`
  sentence), since the normalised API no longer sends empty 404s.
