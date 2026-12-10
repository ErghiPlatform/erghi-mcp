// Package tools registers the Erghi tools on an MCP server.
package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/ErghiPlatform/erghi-mcp/internal/erghi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Options control which tools are offered.
type Options struct {
	// ReadOnly offers only tools that change nothing.
	ReadOnly bool
	// Scopes are the key's scopes. A tool is offered only when the key holds
	// one of the scopes it needs, so the model never sees tools that would
	// just fail. The API enforces scopes regardless.
	Scopes []string
	// WidgetHost serves widget.js, for embed snippets.
	WidgetHost string
	// AppURL is the admin app, linked for steps API keys can't do.
	AppURL string
	// LocalFiles lets the upload tools read a file from this machine by path.
	// Only for the stdio transport, where the server runs as the user next to
	// their files; over HTTP a path would name a file on the server.
	LocalFiles bool
	// HelpDocsURL is the public Erghi documentation site the help tools read
	// (default https://docs.erghi.ai). Tests point it at a local server.
	HelpDocsURL string
	Logger      *slog.Logger
}

type kind int

const (
	read kind = iota
	write
	destructive
)

// errNotConfirmed is returned by destructive tools called without confirm=true.
var errNotConfirmed = errors.New("this action removes or disables something; ask the user to confirm, then call again with confirm=true")

type registry struct {
	server *mcp.Server
	api    *erghi.Client
	opts   Options
	added  []string
}

// Register adds every native tool the key can use and returns their names.
func Register(server *mcp.Server, api *erghi.Client, opts Options) []string {
	r := &registry{server: server, api: api, opts: opts}
	registerWorkspace(r)
	registerAI(r)
	registerKnowledge(r)
	registerBranding(r)
	registerPolicies(r)
	registerChannels(r)
	registerWidgets(r)
	registerIntegrations(r)
	registerReview(r)
	registerGuide(r)
	registerAudit(r)
	registerInsights(r)
	registerReports(r)
	registerCampaigns(r)
	registerWebhooks(r)
	registerReplyEngines(r)
	registerInbox(r)
	registerConversations(r)
	registerAgentWork(r)
	registerContacts(r)
	registerWorkforce(r)
	registerSocial(r)
	registerPortal(r)
	registerHelpDocs(r)
	return r.added
}

func (r *registry) hasAny(scopes []string) bool {
	if len(scopes) == 0 {
		return true
	}
	return slices.ContainsFunc(scopes, func(s string) bool { return slices.Contains(r.opts.Scopes, s) })
}

// missingScope is a scope no key holds: a tool gated on it is never offered.
const missingScope = "\x00missing"

// allOf gates a tool on every listed scope (add's scopes are any-of): it
// returns the first scope when the key holds them all, else missingScope.
func (r *registry) allOf(scopes ...string) []string {
	for _, s := range scopes {
		if !slices.Contains(r.opts.Scopes, s) {
			return []string{missingScope}
		}
	}
	return scopes[:1]
}

// add registers a typed tool. scopes lists the scopes that unlock it (any
// one is enough); nil means any key may call it.
func add[In any](r *registry, k kind, scopes []string, t *mcp.Tool, h func(context.Context, In) (any, error)) {
	if r.opts.ReadOnly && k != read {
		return
	}
	if !r.hasAny(scopes) {
		return
	}
	readOnly := k == read
	isDestructive := k == destructive
	// Tools reach only the workspace's Erghi API unless they say otherwise
	// (the help-docs tools read the public documentation site).
	openWorld := t.Annotations != nil && t.Annotations.OpenWorldHint != nil && *t.Annotations.OpenWorldHint
	t.Annotations = &mcp.ToolAnnotations{
		ReadOnlyHint:    readOnly,
		DestructiveHint: &isDestructive,
		OpenWorldHint:   boolPtr(openWorld),
	}
	mcp.AddTool(r.server, t, func(ctx context.Context, _ *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		out, err := h(ctx, in)
		if err != nil {
			return errorResult(err), nil, nil
		}
		return jsonResult(out), nil, nil
	})
	r.added = append(r.added, t.Name)
}

func boolPtr(b bool) *bool { return &b }

func jsonResult(v any) *mcp.CallToolResult {
	var text string
	switch x := v.(type) {
	case json.RawMessage:
		var pretty any
		if json.Unmarshal(x, &pretty) == nil {
			b, _ := json.MarshalIndent(pretty, "", "  ")
			text = string(b)
		} else {
			text = string(x)
		}
	case string:
		text = x
	default:
		b, err := json.MarshalIndent(x, "", "  ")
		if err != nil {
			return errorResult(err)
		}
		text = string(b)
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}
}

func errorResult(err error) *mcp.CallToolResult {
	msg := err.Error()
	var apiErr *erghi.APIError
	if errors.As(err, &apiErr) {
		msg += apiErrorHint(apiErr)
	}
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: msg}}}
}

// scopeCodes are the 403 codes that mean the key lacks a scope. "" covers
// older servers, which sent many 403s with no code.
var scopeCodes = map[string]bool{
	"": true, "forbidden": true, "scope_required": true, "insufficient_scope": true,
	"all_conversations_required": true, "configure_ai_required": true,
	"contacts_read_required": true, "manage_inbox_settings_required": true,
}

// apiErrorHint adds what to do about an API error, chosen by its code.
func apiErrorHint(e *erghi.APIError) string {
	switch {
	case e.Status == http.StatusForbidden && scopeCodes[e.Code]:
		scope := "the scope this action needs"
		if s := e.Detail("requiredScope"); s != "" {
			scope = "the " + s + " scope"
		}
		return " — the API key may be missing " + scope + "; ask the user to create a key with it in the Erghi admin app (Deploy → Agent API keys)."
	case strings.HasPrefix(e.Code, "plan_") || e.Code == "copilot_plan_not_eligible":
		return " — the workspace's plan doesn't include this; the owner can upgrade under Billing in the Erghi admin app."
	case e.Status == http.StatusTooManyRequests && e.RetryAfter > 0:
		return fmt.Sprintf(" — wait %d seconds before trying again.", e.RetryAfter)
	}
	return ""
}

func requireConfirm(confirm bool) error {
	if !confirm {
		return errNotConfirmed
	}
	return nil
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// id validates a resource id before it goes into a URL path, so a model can't
// steer a request to another endpoint with something like "../billing".
func id(name, v string) (string, error) {
	if !uuidPattern.MatchString(v) {
		return "", fmt.Errorf("%s must be a UUID, got %q", name, v)
	}
	return v, nil
}

// requireHTTPS refuses an address the platform will send data or credentials
// to unless it is an https URL with a host, before anything reaches the API.
// The error names only the scheme and host: a webhook or Slack URL often
// carries a secret in its path or query, and errors end up in transcripts.
func requireHTTPS(name, v string) error {
	u, err := url.Parse(strings.TrimSpace(v))
	if err != nil || u.Host == "" || !strings.EqualFold(u.Scheme, "https") {
		got := "an address that isn't a URL"
		if err == nil && (u.Scheme != "" || u.Host != "") {
			got = fmt.Sprintf("%q", u.Scheme+"://"+u.Host)
		}
		return fmt.Errorf("%s must be an https:// URL with a host (got %s); Erghi sends requests and credentials to it, so plain http is refused", name, got)
	}
	return nil
}

// optionalHTTPS is requireHTTPS for a value that may be left out.
func optionalHTTPS(name string, v *string) error {
	if v == nil || *v == "" {
		return nil
	}
	return requireHTTPS(name, *v)
}
