# Erghi MCP server

Set up and run an [Erghi](https://erghi.ai) workspace from any MCP client (Claude Desktop, Claude Code, Cursor, VS Code…) without opening the admin app. It covers the AI assistant, knowledge base, branding, chat widgets, messaging channels, action policies, audit log and conversations.

It runs as a small Docker container (about 12 MB, distroless, non-root) and authenticates with an **Erghi workspace API key**.

## 1. Create an API key

In the Erghi admin app, go to **Deploy → Agent API keys → + Create Key**. Then:

- Pick only the scopes you need. You can't give a key a permission you don't have yourself.
- Copy the client ID and secret. The secret is shown once.

| Scope | Unlocks |
|---|---|
| `chat:read` | Read conversations and page through all their messages; read a conversation's internal notes and labels, and the labels, teams, assignable members and shared macros to work with |
| `chat:write` | Work conversations: reply, resolve and reopen, internal notes, labels, assign and unassign, snooze, priority, team, bulk actions, shared macros, and the reply copilot (draft, summarize, rewrite, translate; each use counts as an AI reply) |
| `contacts:read` | Search and read contacts (name, email, phone, recent conversations). Personal data: never on by default, and every read is audited. |
| `contacts:write` | Edit a contact's name, email and phone. Never on by default; every edit is audited. |
| `configure_ai` | Help centre articles, assistant model and persona, knowledge base (including file uploads), website crawls, channels (Telegram/Slack/WhatsApp/email), action policies, AI and voice usage, reply engines (the user's own agents that answer a widget instead of Erghi AI) and which widget they answer |
| `manage_workspace_identity` | Company name, colours, logo, widget theme, legal and support links, custom domain |
| `manage_widgets` | Create, configure and deactivate chat widgets; embed code; proactive widget campaigns; read the reply-engine names and which one answers a widget |
| `manage_integrations` | Connect the product's APIs from OpenAPI documents, set request bindings and AI instructions, test, turn on or off. Outgoing webhooks. Never integration credentials. Webhooks also need `chat:read`, since they send conversation content. |
| `view_audit_logs` | Security and configuration audit log |
| `manage_inbox_settings` | WhatsApp message templates, automatic labels, how conversations are organised: labels, saved replies, teams, inbox members, assignment, business hours, SLA policies, automation rules, the satisfaction survey. Not conversations themselves. |
| `manage_workforce` | The support floor: force an agent's status or sign them out, away reasons, routing skills and agent routing profiles, workforce and assignment settings, and the live board. Needs a server with workforce management. |
| `moderate_social` | The social inbox: read comments and posts of connected Facebook Pages and Instagram accounts, hide or unhide, mark done, reply (publicly or privately). Settings of a connected account need `configure_ai`. Connecting an account is done in the dashboard. |
| `view_insights` | Savings figures, CSV exports, conversation insights (topics, sentiment, outcomes), support reports, workforce and social reports and satisfaction-survey answers (read-only). Create the key with the "Read conversation insights" scope under Deploy → Agent API keys; Free workspaces get a plan_upgrade_required error. |

The server only offers tools the key's scopes allow. The API checks every scope again on its own side.

## 2. Add it to your MCP client

### Claude Code

Replace `YOUR_CLIENT_ID` and `YOUR_CLIENT_SECRET` with the full values from step 1:

```bash
claude mcp add erghi \
  -e ERGHI_CLIENT_ID=YOUR_CLIENT_ID -e ERGHI_CLIENT_SECRET=YOUR_CLIENT_SECRET \
  -- docker run -i --rm -e ERGHI_CLIENT_ID -e ERGHI_CLIENT_SECRET \
  ghcr.io/erghiplatform/erghi-mcp:latest
```

The `-e` options before `--` store the key in Claude Code's config (`~/.claude.json`); the bare `-e NAME` options after it hand those values to the container. Then run `claude mcp list` and check that `erghi` shows **Connected**.

If you only ever start Claude Code from a terminal, you can leave out the first pair of `-e` options and `export ERGHI_CLIENT_ID=… ERGHI_CLIENT_SECRET=…` in that shell instead, so the secret isn't written to the config. Claude Code started from the desktop app doesn't see your shell's variables, so use the form above there.

### Claude Desktop / Cursor / any stdio client

```json
{
  "mcpServers": {
    "erghi": {
      "command": "docker",
      "args": ["run", "-i", "--rm",
               "-e", "ERGHI_CLIENT_ID", "-e", "ERGHI_CLIENT_SECRET",
               "ghcr.io/erghiplatform/erghi-mcp:latest"],
      "env": {
        "ERGHI_CLIENT_ID": "YOUR_CLIENT_ID",
        "ERGHI_CLIENT_SECRET": "YOUR_CLIENT_SECRET"
      }
    }
  }
}
```

### Podman instead of Docker

Use Podman's full path as the command, for example `/opt/podman/bin/podman` (macOS installer) or `/usr/bin/podman` (Linux); `which podman` prints it. The arguments stay the same. A shell alias such as `alias docker=podman` doesn't work: MCP clients start the server without your shell, so they never see the alias.

### If it doesn't connect

- **`Executable not found in $PATH: "docker"`**: the client can't find Docker. Use the full path to `docker` (`which docker`) or Podman (above) as the command.
- **`401 (invalid_client)` in the server log, or "Connection closed"**: the client ID or secret is wrong, incomplete or still the placeholder, or the key was revoked or has expired. The secret is shown only once; if you don't have it, revoke the key and create a new one.
- **Variables are empty**: the client started the server without the key. Put the key in the server's config (`-e` before `--` for Claude Code, `env` in the JSON) rather than in your shell.

To see the server's own error, run the same command in a terminal with the two variables set; it prints why it stopped.

### Pointing it at a local Erghi API

Inside a container, `localhost` is the container itself, so `-e ERGHI_API_URL=http://localhost:5080` can't reach an API on your machine. Add `--network host` to the `docker run` (or `podman run`) arguments so the container shares the host's network:

```bash
docker run -i --rm --network host -e ERGHI_CLIENT_ID -e ERGHI_CLIENT_SECRET \
  -e ERGHI_API_URL=http://localhost:5080 ghcr.io/erghiplatform/erghi-mcp:latest
```

That works on Linux, and on macOS or Windows when the API runs in the same Docker or Podman VM (for example the local Erghi stack under Podman). With Docker Desktop, host networking must be turned on in its settings. `host.docker.internal` (`host.containers.internal` for Podman) reaches the host too, but only over `https`: the server sends the key over plain `http` to loopback addresses only, so `http://host.docker.internal:5080` is refused. For a plain-`http` API running directly on a Mac or Windows host, run the server without Docker (below) with `ERGHI_API_URL=http://localhost:5080`.

### Without Docker

```bash
go install github.com/ErghiPlatform/erghi-mcp/cmd/erghi-mcp@latest
```

Then use `erghi-mcp` as the command.

## 3. Set up your workspace with a prompt

Right after sign-up, the Erghi dashboard shows a **Get your assistant live** checklist with four steps. The `setup_erghi` prompt works through the same steps from your MCP client, and `get_setup_checklist` reports where you are. It reports five steps: the dashboard's four (marked `onDashboard: true`) plus naming the assistant, which the dashboard doesn't show. It checks each step through an endpoint the key can read, so a step the key has no scope for shows as `unknown`:

| Dashboard step | How the MCP server does it | Scope needed |
|---|---|---|
| *(not on the dashboard)* Name the assistant and give it instructions | `update_branding` | `configure_ai` |
| Create a widget | `create_widget`, `get_widget_embed_code` | `manage_widgets` |
| Add knowledge | `crawl_website`, `add_faq`, `add_knowledge_document`, then `test_assistant` | `configure_ai` |
| Invite a teammate | Not possible with a key (team members are human-only). The checklist links to the admin app. | n/a |
| Get your first conversation | You send a message through the widget on your site; `get_setup_checklist` and `get_conversation` confirm it | `chat:read` |

For a full setup, create a key with `configure_ai`, `manage_workspace_identity`, `manage_widgets` and `chat:read`. Add `manage_integrations` if the assistant should call your product's API.

Prompts:

| Prompt | What it does |
|---|---|
| `setup_erghi` | Works through the dashboard checklist end to end (arguments: `company`, `website`, `language`) |
| `configure_ai_assistant` | Tune the persona, instructions, hand-off and model |
| `build_knowledge_base` | Crawl a site, add documents and FAQs, find gaps |
| `brand_widget` | Match the widget's look and messages to your brand |
| `install_widget` | Create or choose a widget, restrict it to your domains, get the snippet |
| `analyze_product` | Study the product (website, docs, API), map what customers ask to knowledge, integrations, policies and hand-off, then apply the plan (arguments: `website`, `api`, `focus`) |
| `connect_integration` | Connect an API safely: choose endpoints, bind the user's identity, write AI instructions, add policies (arguments: `name`, `spec`, `baseUrl`) |

Clients that don't support MCP prompts can paste the example prompts from [docs/example-prompts.md](docs/example-prompts.md). The shortest one:

> Set up Erghi for Acme (https://acme.com, main language Arabic). Start with get_setup_checklist and work through every step that isn't done, checking with me before each change. Finish by showing me the checklist again.

## Tools

| Area | Tools |
|---|---|
| Key, setup and analysis | `get_api_key_info`, `get_setup_checklist`, `review_chat_setup`, `get_erghi_guide` |
| Erghi help | `search_erghi_help`, `read_erghi_help_page`. Search and read Erghi's own public help at [docs.erghi.ai](https://docs.erghi.ai) (Help, Product and Developers sections). No scope needed: they read public pages only and never call the Erghi API |
| AI | `get_ai_settings`, `list_available_models`, `update_ai_settings`, `get_ai_cost_usage`, `get_voice_usage` |
| Knowledge base | `list_knowledge_documents`, `add_knowledge_document`, `upload_knowledge_file`\*, `add_faq`, `retry_document_embedding`, `delete_knowledge_document`, `search_knowledge_base`, `crawl_website`, `get_crawl_job`, `cancel_crawl_job`, `schedule_website_crawl`, `list_crawl_schedules`, `disable_crawl_schedule`, `test_assistant` |
| Branding & persona | `get_branding`, `update_branding`, `upload_logo`\*, `remove_logo`, `set_custom_domain`, `verify_custom_domain` |
| Action policies | `list_action_policies`, `list_protected_operations`, `get_action_policy`, `get_action_policy_stats`, `get_operation_fields`, `test_action_policy`, `create_action_policy`, `update_action_policy`, `set_action_policy_active`, `delete_action_policy` |
| Channels | `get_channel_status`, `connect_telegram`, `connect_slack`, `connect_whatsapp`, `connect_email`, `disconnect_channel` |
| Widgets | `list_widgets`, `get_widget`, `create_widget`, `update_widget`, `deactivate_widget`, `get_widget_embed_code` |
| Widget campaigns | `list_campaigns`, `get_campaign`, `create_campaign`, `update_campaign`, `delete_campaign` |
| Integrations | `list_integrations`, `get_integration`, `add_integration_from_openapi`, `replace_integration_spec`, `refresh_integration_endpoints`, `update_integration_base_url`, `set_integration_tool_context`, `set_endpoint_timeout`, `set_integration_active`, `test_integration_endpoint`, `delete_integration` |
| Reply engines | `list_reply_engines`, `get_reply_engine`, `create_reply_engine`, `update_reply_engine`, `delete_reply_engine`, `set_reply_engine_active`, `rotate_reply_engine_secret`, `test_reply_engine`, `get_reply_engine_health`, `list_reply_engine_turns`, `get_widget_reply_engine`, `set_widget_reply_engine`. Admin side only: an agent that answers visitors uses the runtime API through the SDKs with an `agent:runtime` key, not this server. Creating, changing, re-keying or binding an engine is offered only to a key that holds `agent:runtime` as well as `configure_ai` (the API requires both, because an engine receives every visitor transcript); sending contact details to an engine also needs `contacts:read`. |
| Webhooks | `list_webhook_event_types`, `list_webhooks`, `get_webhook`, `create_webhook`, `update_webhook`, `delete_webhook`, `rotate_webhook_secret`, `send_test_webhook`, `list_webhook_deliveries`, `get_webhook_delivery`, `retry_webhook_delivery` |
| Inbox settings | Labels: `list_conversation_labels`, `create_conversation_label`, `update_conversation_label`, `delete_conversation_label`. Saved replies: `list_saved_replies`, `create_saved_reply`, `update_saved_reply`, `delete_saved_reply`. Teams: `list_teams`, `get_team`, `create_team`, `update_team`, `delete_team`, `list_team_members`, `add_team_member`, `remove_team_member`. Routing: `list_assignable_members`, `list_inbox_members`, `add_inbox_member`, `remove_inbox_member`, `get_assignment_settings`, `update_assignment_settings`. Hours and SLAs: `get_business_hours`, `set_business_hours`, `clear_inbox_business_hours`, `list_sla_policies`, `get_sla_policy`, `create_sla_policy`, `update_sla_policy`, `delete_sla_policy`. Automations: `list_automations`, `get_automation`, `create_automation`, `update_automation`, `delete_automation`, `reorder_automations`, `test_automation`, `list_automation_runs`. Survey: `get_csat_settings`, `update_csat_settings` |
| Workforce | `manage_workforce`: `set_agent_status`, `sign_out_agent`, `create_away_reason`, `update_away_reason`, `archive_away_reason`, `create_routing_skill`, `update_routing_skill`, `archive_routing_skill`, `get_agent_routing_profile`, `update_agent_routing_profile`, `update_workforce_settings`, `get_workforce_settings`, `get_workforce_live`, `list_away_reasons`, `list_routing_skills` (and `get_assignment_settings`, `update_assignment_settings`). Reports (`view_insights`): `get_agent_status_report`, `get_agent_status_timeline`, `get_agent_performance_report` |
| Social inbox | Settings (`configure_ai`): `list_social_connections`, `get_social_connection_settings`, `update_social_connection_settings`, `get_social_disconnect_preview`, `disconnect_social_connection` (needs `confirm=true`; deletes Erghi's Meta token, and reconnecting needs a person to sign in with Meta in the admin app). Comments (`moderate_social`): `list_social_inbox_accounts`, `list_social_posts`, `list_social_comments`, `hide_social_comment`, `unhide_social_comment`, `mark_social_comment_done`, `reply_to_social_comment`, `private_reply_to_social_comment`, `ignore_social_commenter`. Report (`view_insights`): `get_social_report` |
| Help centre | `configure_ai`: `list_help_articles`, `get_help_article`, `preview_help_article`, `create_help_article`, `update_help_article`, `publish_help_article`, `unpublish_help_article`, `reindex_help_article`, `delete_help_article`, `accept_help_article_sync`, `dismiss_help_article_sync`. Saving only makes a draft; nothing is public or in the assistant's knowledge until `publish_help_article` |
| WhatsApp templates | `manage_inbox_settings`: `list_whatsapp_templates`, `create_whatsapp_template`, `update_whatsapp_template`, `submit_whatsapp_template` (to Meta for review), `sync_whatsapp_templates`, `delete_whatsapp_template`. A `chat:read` key can't list templates: the API lets people who see conversations read them, and a key can't hold that permission |
| Savings | `get_savings_summary`, `get_savings_settings` (`view_insights`). Changing the savings settings is people-only |
| CSV exports | `export_report_csv`, `export_agent_status_report_csv`, `export_agent_performance_report_csv`, `export_social_report_csv`, `export_insights_csv` (`view_insights`; workforce and insights exports need a plan that includes them) |
| Automatic labels | `get_auto_labels`, `set_auto_labels` (`manage_inbox_settings`; plan-gated, otherwise `plan_upgrade_required`) |
| Audit | `list_audit_logs` |
| Insights and reports | `get_insights_summary`, `list_insight_conversations`, `get_report_summary`, `get_first_response_distribution`, `get_report_breakdown`, `list_csat_responses` (need the `view_insights` scope). The report tools and `export_report_csv` filter by `agentId`, `teamId`, `widgetId` and `channel`; `list_csat_responses` takes `agentId` and `teamId` only and refuses the other two |
| Conversations | `list_conversations`, `get_conversation`, `send_reply`, `resolve_conversation`, `get_billing_plans` (forwarded from Erghi's hosted MCP endpoint), `list_conversation_messages` |
| Working conversations | Read (`chat:read`): `get_agent_inbox_options`, `list_conversation_notes`, `list_labels_on_conversation`. Act (`chat:write`): `add_conversation_note`, `add_label_to_conversation`, `remove_label_from_conversation`, `assign_conversation`, `unassign_conversation`, `snooze_conversation`, `unsnooze_conversation`, `set_conversation_priority`, `set_conversation_team`, `reopen_conversation`, `bulk_update_conversations`, `apply_macro`, `run_reply_copilot` |
| Contacts | `list_contacts`, `get_contact` (`contacts:read`), `update_contact` (`contacts:write`) |

[docs/COVERAGE.md](docs/COVERAGE.md) lists every API route an API key can call, the scope it needs and the tool that uses it, and says why the few others are not exposed.

\* Reads a file from this computer, so it is offered only in stdio mode (not with `ERGHI_MCP_TRANSPORT=http`). It takes an absolute path, skips hidden files, and accepts only the listed file types and sizes (knowledge: PDF, Word (.docx), .txt, .text, Markdown (.md, .markdown), CSV up to 10 MB; logo: PNG, JPEG, WebP up to 1 MB).

## Everything that shapes a reply

Each visitor message is answered from the persona and instructions, the knowledge base excerpts that match it, the integration tools the model may call (with their bindings and AI instructions), the action policies that gate those calls, the hand-off settings and the model. `get_erghi_guide` returns Erghi's own guide to each part, so the AI client works from how Erghi actually behaves rather than guesses:

| Topic | Covers |
|---|---|
| `how_replies_work` | Every step from message to reply, and the tool that controls each |
| `product_analysis` | How to study a product and map customer questions to Erghi |
| `knowledge` | Reference vs instruction documents, FAQs, crawling, testing |
| `integrations` | Connecting an API; `identity`, `secret`, `metadata` and `conversation` placeholders |
| `policies` | Required steps, verified identity, argument rules |
| `security` | What keys can and can't do |
| `workforce_and_social` | Agent status, away reasons, skills and routing; the Facebook/Instagram social inbox |

`review_chat_setup` reads all of it (as far as the key's scopes allow) and returns findings ranked by severity, for example:

- an endpoint where the model fills `user_id` itself instead of a `{{identity.sub}}` binding;
- a binding that holds a literal token;
- a data-changing endpoint with no action policy;
- an empty knowledge base or a widget any site can embed.

## Configuration

| Variable | Default | Notes |
|---|---|---|
| `ERGHI_CLIENT_ID` | (none, required) | API key client ID |
| `ERGHI_CLIENT_SECRET` / `ERGHI_CLIENT_SECRET_FILE` | (none, required) | Secret, or a path to a file holding it (Docker/Kubernetes secrets) |
| `ERGHI_API_URL` | `https://api.erghi.ai` | Must be `https` (plain `http` is accepted for `localhost` only) |
| `ERGHI_WIDGET_HOST` | `https://chat.erghi.ai` | Used in embed snippets |
| `ERGHI_APP_URL` | `https://app.erghi.ai` | Admin app, linked for steps a key can't do |
| `ERGHI_MCP_READ_ONLY` | `false` | `true` offers only tools that change nothing |
| `ERGHI_MCP_TRANSPORT` | `stdio` | `http` serves streamable HTTP at `/mcp` |
| `ERGHI_MCP_HTTP_ADDR` | `127.0.0.1:8080` | Listen address in HTTP mode. Use `0.0.0.0:8080` inside a container. |
| `ERGHI_MCP_HTTP_TOKEN` / `_FILE` | (none) | Required in HTTP mode, at least 32 characters. Clients send `Authorization: Bearer <token>`. |

HTTP mode, for a shared or remote setup:

```bash
docker run --rm -p 127.0.0.1:8080:8080 \
  -e ERGHI_CLIENT_ID -e ERGHI_CLIENT_SECRET \
  -e ERGHI_MCP_TRANSPORT=http -e ERGHI_MCP_HTTP_ADDR=0.0.0.0:8080 \
  -e ERGHI_MCP_HTTP_TOKEN="$(openssl rand -hex 32)" \
  ghcr.io/erghiplatform/erghi-mcp:latest
```

Put it behind TLS before you expose it beyond localhost. Anyone holding the HTTP token can act with the API key's permissions.

## Security model

- **Least privilege.** A key holds only the scopes it was created with, only in its own workspace.
  - Human-only permissions (billing, users, account deletion) can't be granted to a key at all.
  - With `manage_integrations` a key can connect and configure APIs, but integration credentials, the widget identity secret and API keys stay human-only (403 `api_key_not_allowed`). Once an integration has credentials, a key can't change its base URL, so it can't redirect them to another server.
  - Endpoints are closed to keys unless they are explicitly opened for a scope.
- **Short-lived tokens, fast revocation.** The key is exchanged for a two-hour token and renewed automatically. Revoking or expiring the key in the admin app stops it within about 30 seconds, including tokens already issued.
- **Destructive actions need `confirm=true`.** This covers deletes, disconnects, deactivations, removing team or inbox members, replacing an integration's spec, rotating a webhook secret, uploading a local file, and testing any integration endpoint that isn't a GET (it runs against the real system). Creating or changing a reply engine, enabling or disabling one, rotating its secret, and choosing which engine answers a widget need it too: they decide where visitor conversations go and whether Erghi AI stops answering. Creating a webhook, or pointing one at a new address, also needs it: a webhook sends conversation content to that address. So do bulk conversation actions and running a macro, which can send a saved reply to the customer. The model is told to set it only after you explicitly agree. **One rule for confirm:** it is needed to delete, remove, disconnect or deactivate something, to make something public, for anything that sends data to an outside address or a real system or changes where conversations go, and for a replacement that discards something you cannot read back (`upload_logo` needs it only when a logo already exists). Additive or read-back-able edits do not need it: adding an inbox member, creating a help article draft, editing a help article, creating a label, and `set_auto_labels` with a list that keeps every current rule. Publishing a help article needs confirm (it goes public and into the assistant's answers), and so do unpublishing or deleting one, accepting or dismissing a GitHub update to it (one side's text is discarded), submitting a WhatsApp template to Meta, and a `set_auto_labels` list that drops a current rule or is empty (which switches automatic labels off). URLs you give for webhooks, Slack, integrations and reply engines must be `https://`; plain `http` is refused.
- **Read-only mode** (`ERGHI_MCP_READ_ONLY=true`) for audits and dashboards.
- **No path steering.** Resource ids are validated as UUIDs, and channel names and inbox types against fixed lists, before they reach a URL.
- **Local files only in stdio mode.** `upload_knowledge_file` and `upload_logo` exist only when the server runs on your own computer, read only the absolute path you name, and refuse hidden files, other file types and oversize files.
- **Bounded output.** API responses over 1 MB are refused, so a single call can't flood the model's context.
- **Help pages are read, not trusted.** `search_erghi_help` and `read_erghi_help_page` fetch only `https://docs.erghi.ai` pages listed in its sitemap, send no credentials, refuse redirects to any other host and pages over 1 MB, and cache pages for an hour. They make outgoing requests from wherever the server runs, HTTP mode included.
- **Secrets stay out of logs and URLs.**
  - Credentials come from the environment or a secrets file.
  - Logs go to stderr and never include the secret.
  - The API URL must be HTTPS.
- **Prompt-injection hygiene.** The server instructions and prompts tell the model to treat page, document and conversation content as data. Treat that as defence in depth, not a guarantee: the scopes you grant are the real limit.
- **Audited.** Changes made through a key are recorded in the workspace audit log under the key's client ID. This covers branding, AI settings, knowledge base, integration, action policy and channel changes, every change a key makes to a conversation (notes, labels, assignment, snooze, priority, team, status, macros), every contact read and edit, plus key creation and revocation.
- **A key acts as itself.** It is never a workspace member: a note it adds shows the key's name followed by "(API key)", and the key can't edit or delete notes. A key sees every conversation in its workspace, which is why only someone who can see every conversation can create one.

### Deliberately not available through a key

Billing and plan changes, inviting or removing workspace members and changing roles, API keys, integration credentials, the widget identity secret, single sign-on, website/site registration, creating workspaces, and account deletion. Use the admin app for those. Connecting Facebook, Instagram or WhatsApp through Meta's sign-in popup also needs a person in the browser (`connect_whatsapp` sets WhatsApp up with a token instead), and the reply-engine runtime calls (answering a turn, typing, hand-off) belong to your own engine through the SDKs, not to an MCP session. Personal settings (your notifications, preferences, saved views) belong to a person, not a key.

For contacts, blocking, unblocking, erasure and contact notes stay with people. Personal macros are never visible to a key; only shared ones are.

## Development

```bash
go test ./...
go build ./cmd/erghi-mcp
docker build -t erghi-mcp .
```

Releases: pushing a `vX.Y.Z` tag publishes `ghcr.io/erghiplatform/erghi-mcp` for amd64 and arm64. See [CHANGELOG.md](CHANGELOG.md).

**Release order:** the next release must be tagged only after the Erghi backend with the reports fixes (agent, team, widget and channel filters on every report, and the new summary fields) is deployed. An older API ignores those filters on the reports, so the answers would look filtered and cover everything.

## License

MIT
