# API coverage

Which Erghi API routes an API key can call, the scope each needs, and the tool in this
server that calls it. Built from the Erghi backend's controllers (route, verb,
authorization policy and `[ApiKeyAccess]` attributes) and this repository's tools, as of
2026-12-10. When the backend adds a route a key can reach, add a tool or a row here that
says why not.

## Summary

| | Routes |
|---|---|
| Routes an API key can call | 238 |
| Called by a tool | 225 |
| Not exposed, with a reason below | 13 |
| Routes a key can never call (people only, anonymous, or internal) | 198 |

Before this change 224 of the 238 were covered. This change added
`disconnect_social_connection` (the Facebook/Instagram disconnect route), plus
`search_erghi_help` and `read_erghi_help_page`, which read the public help at
docs.erghi.ai and call no API route.

Some tools call no route of their own: `get_erghi_guide` and `review_chat_setup` work
from built-in guides and other tools' reads, `get_widget_embed_code` builds a snippet, and `get_api_key_info` reads the key's
own token.
`list_conversations`, `get_conversation`, `send_reply`, `resolve_conversation` and
`get_billing_plans` are forwarded to Erghi's hosted MCP endpoint (`/api/mcp`), which
calls the routes listed against them.

Scopes: `chat:read`, `chat:write`, `contacts:read`, `contacts:write` and `agent:runtime`
are agent scopes. The rest are workspace permissions granted to the key. "a or b" means
either one is enough.

## Not exposed

| Route | Why |
|---|---|
| `POST /api/admin/widgets` | Older duplicate of `POST /api/widgets`, which `create_widget` uses. |
| `POST /api/v1/channels/meta/connect`, `POST /api/v1/channels/meta/connect/exchange`, `GET /api/v1/channels/meta/login-config` | Connecting Facebook or Instagram needs a person to finish Meta's sign-in in the browser. An MCP client has no browser session to complete it. |
| `POST /api/v1/channels/whatsapp/embedded-signup`, `GET /api/v1/channels/whatsapp/signup-config` | WhatsApp Embedded Signup is the same kind of Meta popup. `connect_whatsapp` sets WhatsApp up with a token instead. |
| `GET /api/v1/agent/turns/{turnId}` and its `replies`, `typing`, `handoff`, `decline`; `POST /api/v1/agent/conversations/{id}/take-back` and `/bot-messages` (`agent:runtime`) | The reply-engine runtime protocol. Erghi sends a time-boxed turn to the customer's own engine, which answers with these calls. An MCP session cannot receive turns. Use the SDK runtime. Configuring engines is covered (`list_reply_engines` and the rest). |

## Routes a key can never call

These are refused for every API key by the backend, so no tool can offer them:

- **People-only permissions.** Billing and plan changes, invoices, checkout and the
  savings settings write (`manage_billing`, 10 routes). Members, roles and single sign-on
  (`manage_users`, 14). Blocking, unblocking, deleting and merging contacts
  (`manage_contacts`, 7).
- **`[HumanOnly]` routes (13).** API keys, the widget identity secret, integration
  credentials, website/site registration, and one legacy hand-back route.
- **The admin app's own conversation routes (`view_conversations`, 56).** A key works
  conversations through the `/api/v1/agent/*` routes above instead. What has no key
  route: saved views, personal notifications, the "my status" and "my offers" workforce
  routes, macro management, contact notes, sending a WhatsApp template inside a
  conversation, and the mention list.
- **Signed-in person, no permission (36).** Personal account settings (two-factor,
  preferences, account deletion), creating and listing workspaces, platform admin,
  the legacy `/api/conversations` admin routes, Shopify store linking, and the token
  exchange a key's client itself uses.
- **Anonymous or service-to-service (62).** The chat widget and visitor routes, public
  help-centre and branding pages, sign-up, inbound webhooks from Meta, WhatsApp,
  Telegram, Shopify, email and payments, and internal routes between Erghi services.

## Routes by area

### Action policy

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/admin/action-policies` | `configure_ai` | `list_action_policies` |
| Create | `POST /api/v1/admin/action-policies` | `configure_ai` | `create_action_policy` |
| List operations | `GET /api/v1/admin/action-policies/operations` | `configure_ai` | `list_protected_operations` |
| Operation fields | `GET /api/v1/admin/action-policies/operations/{operationId}/fields` | `configure_ai` | `get_operation_fields` |
| Stats | `GET /api/v1/admin/action-policies/stats` | `configure_ai` | `get_action_policy_stats` |
| Test | `POST /api/v1/admin/action-policies/test` | `configure_ai` | `test_action_policy` |
| Delete | `DELETE /api/v1/admin/action-policies/{id:guid}` | `configure_ai` | `delete_action_policy` |
| Get | `GET /api/v1/admin/action-policies/{id:guid}` | `configure_ai` | `get_action_policy` |
| Update | `PUT /api/v1/admin/action-policies/{id:guid}` | `configure_ai` | `update_action_policy` |
| Set active | `PATCH /api/v1/admin/action-policies/{id:guid}/active` | `configure_ai` | `set_action_policy_active` |

### Admin

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Create widget | `POST /api/admin/widgets` | `manage_widgets` | not exposed: older duplicate of POST /api/widgets, which create_widget uses |

### Agent runtime conversations

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Bot message | `POST /api/v1/agent/conversations/{id:guid}/bot-messages` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |
| Take back | `POST /api/v1/agent/conversations/{id:guid}/take-back` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |

### Agent turns

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/agent/turns/{turnId:guid}` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |
| Decline | `POST /api/v1/agent/turns/{turnId:guid}/decline` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |
| Handoff | `POST /api/v1/agent/turns/{turnId:guid}/handoff` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |
| Reply | `POST /api/v1/agent/turns/{turnId:guid}/replies` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |
| Typing | `POST /api/v1/agent/turns/{turnId:guid}/typing` | `agent:runtime` | not exposed: part of the reply-engine runtime protocol. Erghi sends a time-boxed turn to your own engine, which answers it with this call; an MCP session cannot receive turns. Use the SDK runtime |

### Ai settings

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/ai-settings` | `configure_ai` | `get_ai_settings` |
| Update | `PUT /api/v1/ai-settings` | `configure_ai` | `update_ai_settings` |
| Get available models | `GET /api/v1/ai-settings/available-models` | `configure_ai` | `list_available_models` |
| Get cost usage | `GET /api/v1/ai-settings/cost-usage` | `configure_ai` | `get_ai_cost_usage` |
| Get voice usage | `GET /api/v1/ai-settings/voice-usage` | `configure_ai` | `get_voice_usage` |

### Api client contacts

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/agent/contacts` | `contacts:read` | `list_contacts` |
| Get | `GET /api/v1/agent/contacts/{id:guid}` | `contacts:read` | `get_contact` |
| Update | `PATCH /api/v1/agent/contacts/{id:guid}` | `contacts:write` | `update_contact` |

### Api client conversation ops

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Bulk | `POST /api/v1/agent/conversations/bulk` | `chat:write` | `bulk_update_conversations` |
| Assign | `POST /api/v1/agent/conversations/{id:guid}/assign` | `chat:write` | `assign_conversation` |
| Copilot | `POST /api/v1/agent/conversations/{id:guid}/copilot` | `chat:write` | `run_reply_copilot` |
| List labels | `GET /api/v1/agent/conversations/{id:guid}/labels` | `chat:read` | `list_labels_on_conversation` |
| Remove label | `DELETE /api/v1/agent/conversations/{id:guid}/labels/{labelId:guid}` | `chat:write` | `remove_label_from_conversation` |
| Add label | `POST /api/v1/agent/conversations/{id:guid}/labels/{labelId:guid}` | `chat:write` | `add_label_to_conversation` |
| Apply macro | `POST /api/v1/agent/conversations/{id:guid}/macros/{macroId:guid}/apply` | `chat:write` | `apply_macro` |
| List notes | `GET /api/v1/agent/conversations/{id:guid}/notes` | `chat:read` | `list_conversation_notes` |
| Add note | `POST /api/v1/agent/conversations/{id:guid}/notes` | `chat:write` | `add_conversation_note` |
| Set priority | `PUT /api/v1/agent/conversations/{id:guid}/priority` | `chat:write` | `set_conversation_priority` |
| Reopen | `POST /api/v1/agent/conversations/{id:guid}/reopen` | `chat:write` | `reopen_conversation` |
| Unsnooze | `DELETE /api/v1/agent/conversations/{id:guid}/snooze` | `chat:write` | `unsnooze_conversation` |
| Snooze | `POST /api/v1/agent/conversations/{id:guid}/snooze` | `chat:write` | `snooze_conversation` |
| Set team | `PUT /api/v1/agent/conversations/{id:guid}/team` | `chat:write` | `set_conversation_team` |
| Unassign | `POST /api/v1/agent/conversations/{id:guid}/unassign` | `chat:write` | `unassign_conversation` |
| Inbox | `GET /api/v1/agent/inbox` | `chat:read` | `get_agent_inbox_options` |

### Api client conversations

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/agent/conversations` | `chat:read` | `list_conversations` |
| Get | `GET /api/v1/agent/conversations/{id:guid}` | `chat:read` | `get_conversation` |
| Close | `POST /api/v1/agent/conversations/{id:guid}/close` | `chat:write` | `resolve_conversation` |
| Messages | `GET /api/v1/agent/conversations/{id:guid}/messages` | `chat:read` | `list_conversation_messages` |
| Send | `POST /api/v1/agent/conversations/{id:guid}/messages` | `chat:write` | `send_reply` |

### Assignable members

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/inbox-settings/members` | `manage_inbox_settings` | `list_assignable_members` |

### Automation rules

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/automations` | `manage_inbox_settings` | `list_automations` |
| Create | `POST /api/v1/automations` | `manage_inbox_settings` | `create_automation` |
| Reorder | `POST /api/v1/automations/reorder` | `manage_inbox_settings` | `reorder_automations` |
| Runs | `GET /api/v1/automations/runs` | `manage_inbox_settings` | `list_automation_runs` |
| Delete | `DELETE /api/v1/automations/{id:guid}` | `manage_inbox_settings` | `delete_automation` |
| Get | `GET /api/v1/automations/{id:guid}` | `manage_inbox_settings` | `list_automation_runs` |
| Update | `PUT /api/v1/automations/{id:guid}` | `manage_inbox_settings` | `update_automation` |
| Test | `POST /api/v1/automations/{id:guid}/test` | `manage_inbox_settings` | `test_automation` |

### Branding

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/branding` | `configure_ai` or `manage_workspace_identity` | `get_branding` |
| Update | `PUT /api/v1/branding` | `configure_ai` or `manage_workspace_identity` | `update_branding` |
| Set custom domain | `POST /api/v1/branding/custom-domain` | `manage_workspace_identity` | `set_custom_domain` |
| Remove logo | `DELETE /api/v1/branding/logo` | `manage_workspace_identity` | `remove_logo` |
| Upload logo | `POST /api/v1/branding/logo` | `manage_workspace_identity` | `upload_logo` |
| Verify domain | `POST /api/v1/branding/verify-domain` | `manage_workspace_identity` | `verify_custom_domain` |

### Business hours

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get workspace | `GET /api/v1/business-hours` | `manage_inbox_settings` | `get_business_hours` |
| Put workspace | `PUT /api/v1/business-hours` | `manage_inbox_settings` | `set_business_hours` |
| Delete inbox | `DELETE /api/v1/inboxes/{type}/{id:guid}/business-hours` | `manage_inbox_settings` | `clear_inbox_business_hours` |
| Get inbox | `GET /api/v1/inboxes/{type}/{id:guid}/business-hours` | `manage_inbox_settings` | `get_business_hours` |
| Put inbox | `PUT /api/v1/inboxes/{type}/{id:guid}/business-hours` | `manage_inbox_settings` | `set_business_hours` |

### Canned responses

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/canned-responses` | `manage_inbox_settings` | `list_saved_replies` |
| Create | `POST /api/v1/canned-responses` | `manage_inbox_settings` | `create_saved_reply` |
| Delete | `DELETE /api/v1/canned-responses/{id:guid}` | `manage_inbox_settings` | `delete_saved_reply` |
| Update | `PUT /api/v1/canned-responses/{id:guid}` | `manage_inbox_settings` | `update_saved_reply` |

### Channel connections

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Disconnect | `DELETE /api/v1/channels/telegram` | `configure_ai` | `disconnect_channel` |
| Get status | `GET /api/v1/channels/telegram` | `configure_ai` | `get_channel_status` |
| Connect | `POST /api/v1/channels/telegram/connect` | `configure_ai` | `connect_telegram` |

### Conversation labels

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/conversation-labels` | `manage_inbox_settings` | `list_conversation_labels` |
| Create | `POST /api/v1/conversation-labels` | `manage_inbox_settings` | `create_conversation_label` |
| Delete | `DELETE /api/v1/conversation-labels/{id:guid}` | `manage_inbox_settings` | `delete_conversation_label` |
| Update | `PUT /api/v1/conversation-labels/{id:guid}` | `manage_inbox_settings` | `update_conversation_label` |

### Csat

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get responses | `GET /api/v1/csat/responses` | `view_insights` | `list_csat_responses` |
| Get settings | `GET /api/v1/csat/settings` | `manage_inbox_settings` | `get_csat_settings` |
| Put settings | `PUT /api/v1/csat/settings` | `manage_inbox_settings` | `update_csat_settings` |

### Email channel

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Disconnect | `DELETE /api/v1/channels/email` | `configure_ai` | `disconnect_channel` |
| Get status | `GET /api/v1/channels/email` | `configure_ai` | `get_channel_status` |
| Connect | `POST /api/v1/channels/email/connect` | `configure_ai` | `connect_email` |

### Help articles

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/help-centre/articles` | `configure_ai` | `list_help_articles` |
| Create | `POST /api/v1/help-centre/articles` | `configure_ai` | `create_help_article` |
| Preview | `POST /api/v1/help-centre/articles/preview` | `configure_ai` | `preview_help_article` |
| Delete | `DELETE /api/v1/help-centre/articles/{id:guid}` | `configure_ai` | `delete_help_article` |
| Get | `GET /api/v1/help-centre/articles/{id:guid}` | `configure_ai` | `get_help_article` |
| Update | `PUT /api/v1/help-centre/articles/{id:guid}` | `configure_ai` | `update_help_article` |
| Publish | `POST /api/v1/help-centre/articles/{id:guid}/publish` | `configure_ai` | `publish_help_article` |
| Reindex | `POST /api/v1/help-centre/articles/{id:guid}/reindex` | `configure_ai` | `reindex_help_article` |
| Accept sync | `POST /api/v1/help-centre/articles/{id:guid}/sync/accept` | `configure_ai` | `accept_help_article_sync` |
| Dismiss sync | `POST /api/v1/help-centre/articles/{id:guid}/sync/dismiss` | `configure_ai` | `dismiss_help_article_sync` |
| Unpublish | `POST /api/v1/help-centre/articles/{id:guid}/unpublish` | `configure_ai` | `unpublish_help_article` |

### Inbox routing

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get assignment settings | `GET /api/v1/assignment-settings` | `manage_inbox_settings` or `manage_workforce` | `get_assignment_settings` |
| Put assignment settings | `PUT /api/v1/assignment-settings` | `manage_inbox_settings` or `manage_workforce` | `update_assignment_settings` |
| List members | `GET /api/v1/inboxes/{type}/{id:guid}/members` | `manage_inbox_settings` | `list_inbox_members` |
| Add member | `POST /api/v1/inboxes/{type}/{id:guid}/members` | `manage_inbox_settings` | `add_inbox_member` |
| Remove member | `DELETE /api/v1/inboxes/{type}/{id:guid}/members/{userId:guid}` | `manage_inbox_settings` | `remove_inbox_member` |

### Insight auto labels

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/insights/auto-labels` | `manage_inbox_settings` | `get_auto_labels` |
| Save | `PUT /api/v1/insights/auto-labels` | `manage_inbox_settings` | `set_auto_labels` |

### Insights

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/insights/conversations` | `view_insights` | `list_insight_conversations` |
| Export | `GET /api/v1/insights/export.csv` | `view_insights` | `export_insights_csv` |
| Summary | `GET /api/v1/insights/summary` | `view_insights` | `get_insights_summary` |

### Integrations

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get all | `GET /api/v1/integrations` | `manage_integrations` | `list_integrations` |
| Upload spec | `POST /api/v1/integrations/upload-spec` | `manage_integrations` | `add_integration_from_openapi` |
| Delete | `DELETE /api/v1/integrations/{id:guid}` | `manage_integrations` | `delete_integration` |
| Get | `GET /api/v1/integrations/{id:guid}` | `manage_integrations` | `get_integration` |
| Update base url | `PATCH /api/v1/integrations/{id:guid}` | `manage_integrations` | `update_integration_base_url` |
| Set active | `PATCH /api/v1/integrations/{id:guid}/active` | `manage_integrations` | `set_integration_active` |
| Set endpoint timeout | `PUT /api/v1/integrations/{id:guid}/endpoints/{endpointId:guid}/timeout` | `manage_integrations` | `set_endpoint_timeout` |
| Set endpoint tool context | `PUT /api/v1/integrations/{id:guid}/endpoints/{endpointId:guid}/tool-context` | `manage_integrations` | `set_integration_tool_context` |
| Refresh endpoints | `POST /api/v1/integrations/{id:guid}/refresh-endpoints` | `manage_integrations` | `refresh_integration_endpoints` |
| Replace spec | `POST /api/v1/integrations/{id:guid}/replace-spec` | `manage_integrations` | `replace_integration_spec` |
| Test | `POST /api/v1/integrations/{id:guid}/test` | `manage_integrations` | `test_integration_endpoint` |
| Set tool context | `PUT /api/v1/integrations/{id:guid}/tool-context` | `manage_integrations` | `set_integration_tool_context` |

### Meta connect

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Connect | `POST /api/v1/channels/meta/connect` | `configure_ai` | not exposed: a person has to finish a Meta sign-in in the browser; use the Erghi dashboard |
| Exchange | `POST /api/v1/channels/meta/connect/exchange` | `configure_ai` | not exposed: a person has to finish a Meta sign-in in the browser; use the Erghi dashboard |
| List | `GET /api/v1/channels/meta/connections` | `configure_ai` | `list_social_connections` |
| Disconnect | `DELETE /api/v1/channels/meta/connections/{id:guid}` | `configure_ai` | `disconnect_social_connection` |
| Login config | `GET /api/v1/channels/meta/login-config` | `configure_ai` | not exposed: a person has to finish a Meta sign-in in the browser; use the Erghi dashboard (it only returns the browser login settings) |

### Meta connection settings

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Disconnect preview | `GET /api/v1/channels/meta/connections/{id:guid}/disconnect-preview` | `configure_ai` | `get_social_disconnect_preview` |
| Get | `GET /api/v1/channels/meta/connections/{id:guid}/settings` | `configure_ai` | `get_social_connection_settings` |
| Put | `PUT /api/v1/channels/meta/connections/{id:guid}/settings` | `configure_ai` | `update_social_connection_settings` |

### Rag

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Start crawl | `POST /api/v1/rag/crawl` | `configure_ai` | `crawl_website` |
| Upsert crawl schedule | `POST /api/v1/rag/crawl/schedule` | `configure_ai` | `schedule_website_crawl` |
| Disable crawl schedule | `DELETE /api/v1/rag/crawl/schedule/{id:guid}` | `configure_ai` | `disable_crawl_schedule` |
| List crawl schedules | `GET /api/v1/rag/crawl/schedules` | `configure_ai` | `list_crawl_schedules` |
| Get crawl job | `GET /api/v1/rag/crawl/{jobId:guid}` | `configure_ai` | `get_crawl_job` |
| Cancel crawl job | `POST /api/v1/rag/crawl/{jobId:guid}/cancel` | `configure_ai` | `cancel_crawl_job` |
| List documents | `GET /api/v1/rag/documents` | `configure_ai` | `list_knowledge_documents` |
| Ingest document | `POST /api/v1/rag/documents/ingest` | `configure_ai` | `add_knowledge_document` |
| Upload document | `POST /api/v1/rag/documents/upload` | `configure_ai` | `upload_knowledge_file` |
| Delete document | `DELETE /api/v1/rag/documents/{documentId:guid}` | `configure_ai` | `delete_knowledge_document` |
| Retry embedding | `POST /api/v1/rag/documents/{documentId:guid}/retry-embedding` | `configure_ai` | `retry_document_embedding` |
| Playground | `POST /api/v1/rag/playground` | `configure_ai` | `test_assistant` |
| Ingest qa pair | `POST /api/v1/rag/qa` | `configure_ai` | `add_faq` |
| Search | `GET /api/v1/rag/search` | `configure_ai` | `search_knowledge_base` |

### Reply engines

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/reply-engines` | `configure_ai` or `manage_widgets` | `list_reply_engines` |
| Create | `POST /api/v1/reply-engines` | `configure_ai` | `create_reply_engine` |
| Delete | `DELETE /api/v1/reply-engines/{id:guid}` | `configure_ai` | `delete_reply_engine` |
| Get | `GET /api/v1/reply-engines/{id:guid}` | `configure_ai` | `get_reply_engine` |
| Update | `PATCH /api/v1/reply-engines/{id:guid}` | `configure_ai` | `update_reply_engine` |
| Disable | `POST /api/v1/reply-engines/{id:guid}/disable` | `configure_ai` | `set_reply_engine_active` |
| Enable | `POST /api/v1/reply-engines/{id:guid}/enable` | `configure_ai` | `set_reply_engine_active` |
| Health | `GET /api/v1/reply-engines/{id:guid}/health` | `configure_ai` | `get_reply_engine_health` |
| Rotate secret | `POST /api/v1/reply-engines/{id:guid}/rotate-secret` | `configure_ai` | `rotate_reply_engine_secret` |
| Test | `POST /api/v1/reply-engines/{id:guid}/test` | `configure_ai` | `test_reply_engine` |
| Turns | `GET /api/v1/reply-engines/{id:guid}/turns` | `configure_ai` | `list_reply_engine_turns` |

### Reports

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Breakdown | `GET /api/v1/reports/breakdown` | `view_insights` | `get_report_breakdown` |
| Export | `GET /api/v1/reports/export.csv` | `view_insights` | `export_report_csv` |
| First response distribution | `GET /api/v1/reports/first-response-distribution` | `view_insights` | `get_first_response_distribution` |
| Summary | `GET /api/v1/reports/summary` | `view_insights` | `get_report_summary` |

### Savings

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get settings | `GET /api/v1/savings/settings` | `view_insights` | `get_savings_settings` |
| Get summary | `GET /api/v1/savings/summary` | `view_insights` | `get_savings_summary` |

### Security audit

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/admin/audit-logs` | `view_audit_logs` | `list_audit_logs` |

### Sla policies

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/sla-policies` | `manage_inbox_settings` | `list_sla_policies` |
| Create | `POST /api/v1/sla-policies` | `manage_inbox_settings` | `create_sla_policy` |
| Delete | `DELETE /api/v1/sla-policies/{id:guid}` | `manage_inbox_settings` | `delete_sla_policy` |
| Get | `GET /api/v1/sla-policies/{id:guid}` | `manage_inbox_settings` | `get_sla_policy` |
| Update | `PUT /api/v1/sla-policies/{id:guid}` | `manage_inbox_settings` | `update_sla_policy` |

### Slack channel

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Disconnect | `DELETE /api/v1/channels/slack` | `configure_ai` | `disconnect_channel` |
| Get status | `GET /api/v1/channels/slack` | `configure_ai` | `get_channel_status` |
| Connect | `POST /api/v1/channels/slack/connect` | `configure_ai` | `connect_slack` |

### Social moderation

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List comments | `GET /api/v1/social/comments` | `moderate_social` | `list_social_comments` |
| Done | `POST /api/v1/social/comments/{id:guid}/done` | `moderate_social` | `mark_social_comment_done` |
| Hide | `POST /api/v1/social/comments/{id:guid}/hide` | `moderate_social` | `hide_social_comment` |
| Ignore contact | `POST /api/v1/social/comments/{id:guid}/ignore-contact` | `moderate_social` | `ignore_social_commenter` |
| Private reply | `POST /api/v1/social/comments/{id:guid}/private-reply` | `moderate_social` | `private_reply_to_social_comment` |
| Reply | `POST /api/v1/social/comments/{id:guid}/reply` | `moderate_social` | `reply_to_social_comment` |
| Unhide | `POST /api/v1/social/comments/{id:guid}/unhide` | `moderate_social` | `unhide_social_comment` |
| List connections | `GET /api/v1/social/connections` | `moderate_social` | `list_social_inbox_accounts` |
| List posts | `GET /api/v1/social/posts` | `moderate_social` | `list_social_posts` |

### Social reports

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/reports/social` | `view_insights` | `get_social_report` |
| Export | `GET /api/v1/reports/social/export.csv` | `view_insights` | `export_social_report_csv` |

### Teams

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/teams` | `manage_inbox_settings` | `list_teams` |
| Create | `POST /api/v1/teams` | `manage_inbox_settings` | `create_team` |
| Delete | `DELETE /api/v1/teams/{id:guid}` | `manage_inbox_settings` | `delete_team` |
| Get | `GET /api/v1/teams/{id:guid}` | `manage_inbox_settings` | `get_team` |
| Update | `PUT /api/v1/teams/{id:guid}` | `manage_inbox_settings` | `update_team` |
| List members | `GET /api/v1/teams/{id:guid}/members` | `manage_inbox_settings` | `list_team_members` |
| Add member | `POST /api/v1/teams/{id:guid}/members` | `manage_inbox_settings` | `add_team_member` |
| Remove member | `DELETE /api/v1/teams/{id:guid}/members/{userId:guid}` | `manage_inbox_settings` | `remove_team_member` |

### Webhooks

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/webhooks` | `manage_integrations` | `list_webhooks` |
| Create | `POST /api/v1/webhooks` | `manage_integrations` | `create_webhook` |
| Get delivery | `GET /api/v1/webhooks/deliveries/{deliveryId:guid}` | `manage_integrations` | `get_webhook_delivery` |
| Retry delivery | `POST /api/v1/webhooks/deliveries/{deliveryId:guid}/retry` | `manage_integrations` | `retry_webhook_delivery` |
| Get event types | `GET /api/v1/webhooks/event-types` | `manage_integrations` | `list_webhook_event_types` |
| Delete | `DELETE /api/v1/webhooks/{id:guid}` | `manage_integrations` | `delete_webhook` |
| Get | `GET /api/v1/webhooks/{id:guid}` | `manage_integrations` | `get_webhook` |
| Update | `PUT /api/v1/webhooks/{id:guid}` | `manage_integrations` | `update_webhook` |
| List deliveries | `GET /api/v1/webhooks/{id:guid}/deliveries` | `manage_integrations` | `list_webhook_deliveries` |
| Rotate secret | `POST /api/v1/webhooks/{id:guid}/rotate-secret` | `manage_integrations` | `rotate_webhook_secret` |
| Send test | `POST /api/v1/webhooks/{id:guid}/test` | `manage_integrations` | `send_test_webhook` |

### Whats app channel connections

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Disconnect | `DELETE /api/v1/channels/whatsapp` | `configure_ai` | `disconnect_channel` |
| Get status | `GET /api/v1/channels/whatsapp` | `configure_ai` | `get_channel_status` |
| Connect | `POST /api/v1/channels/whatsapp/connect` | `configure_ai` | `connect_whatsapp` |
| Embedded signup | `POST /api/v1/channels/whatsapp/embedded-signup` | `configure_ai` | not exposed: WhatsApp Embedded Signup needs a person in the Meta popup; connect_whatsapp sets WhatsApp up with a token instead |
| Get signup config | `GET /api/v1/channels/whatsapp/signup-config` | `configure_ai` | not exposed: settings for the Embedded Signup popup only; connect_whatsapp is the key-friendly path |

### Whats app templates

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/channels/whatsapp/templates` | `manage_inbox_settings` | `list_whatsapp_templates` |
| Create | `POST /api/v1/channels/whatsapp/templates` | `manage_inbox_settings` | `create_whatsapp_template` |
| Sync | `POST /api/v1/channels/whatsapp/templates/sync` | `manage_inbox_settings` | `sync_whatsapp_templates` |
| Delete | `DELETE /api/v1/channels/whatsapp/templates/{id:guid}` | `manage_inbox_settings` | `delete_whatsapp_template` |
| Update | `PUT /api/v1/channels/whatsapp/templates/{id:guid}` | `manage_inbox_settings` | `update_whatsapp_template` |
| Submit | `POST /api/v1/channels/whatsapp/templates/{id:guid}/submit` | `manage_inbox_settings` | `submit_whatsapp_template` |

### Widget

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get widgets | `GET /api/widgets` | `manage_widgets` | `list_widgets` |
| Create widget | `POST /api/widgets` | `manage_widgets` | `create_widget` |
| Delete widget | `DELETE /api/widgets/{id}` | `manage_widgets` | `deactivate_widget` |
| Get widget | `GET /api/widgets/{id}` | `manage_widgets` | `get_widget` |
| Update widget | `PUT /api/widgets/{id}` | `manage_widgets` | `update_widget` |

### Widget campaigns

| Capability | Route | Scope | Tool |
|---|---|---|---|
| List | `GET /api/v1/campaigns` | `manage_widgets` | `list_campaigns` |
| Create | `POST /api/v1/campaigns` | `manage_widgets` | `create_campaign` |
| Delete | `DELETE /api/v1/campaigns/{id:guid}` | `manage_widgets` | `delete_campaign` |
| Get | `GET /api/v1/campaigns/{id:guid}` | `manage_widgets` | `get_campaign` |
| Update | `PUT /api/v1/campaigns/{id:guid}` | `manage_widgets` | `update_campaign` |

### Widget reply engine

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get | `GET /api/v1/widgets/{widgetId:guid}/reply-engine` | `configure_ai` or `manage_widgets` | `get_widget_reply_engine` |
| Put | `PUT /api/v1/widgets/{widgetId:guid}/reply-engine` | `configure_ai` | `set_widget_reply_engine` |

### Workforce

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Get profile | `GET /api/v1/workforce/agents/{userId:guid}/profile` | `manage_workforce` | `get_agent_routing_profile` |
| Put profile | `PUT /api/v1/workforce/agents/{userId:guid}/profile` | `manage_workforce` | `update_agent_routing_profile` |
| Sign out agent | `POST /api/v1/workforce/agents/{userId:guid}/sign-out` | `manage_workforce` | `sign_out_agent` |
| Set agent status | `PUT /api/v1/workforce/agents/{userId:guid}/status` | `manage_workforce` | `set_agent_status` |
| List reasons | `GET /api/v1/workforce/away-reasons` | `manage_workforce` | `list_away_reasons` |
| Create reason | `POST /api/v1/workforce/away-reasons` | `manage_workforce` | `create_away_reason` |
| Archive reason | `DELETE /api/v1/workforce/away-reasons/{id:guid}` | `manage_workforce` | `archive_away_reason` |
| Update reason | `PUT /api/v1/workforce/away-reasons/{id:guid}` | `manage_workforce` | `update_away_reason` |
| Live | `GET /api/v1/workforce/live` | `manage_workforce` | `get_workforce_live` |
| Get settings | `GET /api/v1/workforce/settings` | `manage_workforce` | `get_workforce_settings` |
| Put settings | `PUT /api/v1/workforce/settings` | `manage_workforce` | `update_workforce_settings` |
| List skills | `GET /api/v1/workforce/skills` | `manage_workforce` | `list_routing_skills` |
| Create skill | `POST /api/v1/workforce/skills` | `manage_workforce` | `create_routing_skill` |
| Archive skill | `DELETE /api/v1/workforce/skills/{id:guid}` | `manage_workforce` | `archive_routing_skill` |
| Update skill | `PUT /api/v1/workforce/skills/{id:guid}` | `manage_workforce` | `update_routing_skill` |

### Workforce reports

| Capability | Route | Scope | Tool |
|---|---|---|---|
| Agent performance | `GET /api/v1/reports/agent-performance` | `view_insights` | `get_agent_performance_report` |
| Export performance | `GET /api/v1/reports/agent-performance/export.csv` | `view_insights` | `export_agent_performance_report_csv` |
| Agent status | `GET /api/v1/reports/agent-status` | `view_insights` | `get_agent_status_report` |
| Export | `GET /api/v1/reports/agent-status/export.csv` | `view_insights` | `export_agent_status_report_csv` |
| Timeline | `GET /api/v1/reports/agent-status/timeline` | `view_insights` | `get_agent_status_timeline` |
