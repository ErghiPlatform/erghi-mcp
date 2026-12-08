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
