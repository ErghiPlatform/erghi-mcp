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
