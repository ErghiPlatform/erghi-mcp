package tools

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var allScopes = []string{
	"manage_inbox_settings", "manage_integrations", "manage_widgets", "manage_workspace_identity",
	"view_insights", "chat:read", "configure_ai", "chat:write",
}

func TestRequireHTTPS(t *testing.T) {
	for _, bad := range []string{"http://x.example", "ftp://x.example", "x.example", "https://", ""} {
		if requireHTTPS("u", bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if err := requireHTTPS("u", "https://api.example.com/v1"); err != nil {
		t.Errorf("https refused: %v", err)
	}
	// The error shows scheme and host only, never a path or query that may hold a secret.
	err := requireHTTPS("webhookUrl", "http://hooks.slack.com/services/T000/B000/s3cr3t?token=abc")
	if err == nil || !strings.Contains(err.Error(), `"http://hooks.slack.com"`) {
		t.Errorf("want scheme and host in %v", err)
	}
	for _, leak := range []string{"s3cr3t", "token=abc", "/services"} {
		if err != nil && strings.Contains(err.Error(), leak) {
			t.Errorf("error echoes %q: %v", leak, err)
		}
	}
	if err := requireHTTPS("u", "not a url/with/secret"); err == nil || strings.Contains(err.Error(), "secret") {
		t.Errorf("non-URL: %v", err)
	}
}

func TestPlainHTTPURLsAreRefusedBeforeSending(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	cases := map[string]map[string]any{
		"create_webhook":               {"url": "http://hooks.example.com/x", "eventTypes": []any{"conversation.created"}, "confirm": true},
		"update_webhook":               {"webhookId": uuidA, "url": "http://hooks.example.com/x", "confirm": true},
		"connect_slack":                {"webhookUrl": "http://hooks.slack.com/x"},
		"update_integration_base_url":  {"integrationId": uuidA, "baseUrl": "http://api.example.com"},
		"add_integration_from_openapi": {"name": "x", "specContent": "{}", "baseUrl": "http://api.example.com"},
	}
	for tool, args := range cases {
		res, text := h.call(t, tool, args)
		if !res.IsError || !strings.Contains(text, "https") {
			t.Errorf("%s: want https refusal, got error=%v %q", tool, res.IsError, text)
		}
	}
	for _, c := range h.recorded() {
		if c.method != http.MethodGet {
			t.Errorf("a refused call still sent %s %s", c.method, c.path)
		}
	}
}

func TestChannelOfWidget(t *testing.T) {
	ws := "9b2f0000-0000-0000-0000-000000000001"
	cases := []struct {
		w    map[string]any
		want string
	}{
		{map[string]any{"slug": "whatsapp-" + ws, "workspaceId": ws}, "whatsapp"},
		{map[string]any{"slug": "email-" + ws, "workspaceId": ws}, "email"},
		{map[string]any{"slug": "instagram-17841400000000", "workspaceId": ws}, "instagram"},
		{map[string]any{"slug": "messenger-123", "workspaceId": ws}, "messenger"},
		{map[string]any{"slug": "whatsapp-other", "workspaceId": ws}, ""},
		{map[string]any{"slug": "support-site", "workspaceId": ws}, ""},
		{map[string]any{"slug": "x", "channel": "telegram"}, "telegram"},
	}
	for _, c := range cases {
		if got := channelOfWidget(c.w); got != c.want {
			t.Errorf("%v = %q, want %q", c.w, got, c.want)
		}
	}
}

func TestEnumValue(t *testing.T) {
	if v, err := enumValue("status", " Queued ", conversationStatuses); err != nil || v != "queued" {
		t.Errorf("got %q %v", v, err)
	}
	if v, err := enumValue("status", "", conversationStatuses); err != nil || v != "" {
		t.Errorf("empty: %q %v", v, err)
	}
	_, err := enumValue("status", "escalated", conversationStatuses)
	if err == nil || !strings.Contains(err.Error(), "queued") {
		t.Errorf("want error listing real values, got %v", err)
	}
}

func TestReportAndInsightFiltersAreValidated(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	bad := []struct {
		tool string
		args map[string]any
	}{
		{"get_report_summary", map[string]any{"responder": "robot"}},
		{"get_report_breakdown", map[string]any{"groupBy": "planet"}},
		{"get_report_breakdown", map[string]any{}},
		{"get_insights_summary", map[string]any{"sentiment": "angry"}},
		{"list_insight_conversations", map[string]any{"outcome": "won"}},
	}
	for _, c := range bad {
		if res, _ := h.call(t, c.tool, c.args); !res.IsError {
			t.Errorf("%s %v accepted", c.tool, c.args)
		}
	}
	if n := len(h.recorded()); n != 0 {
		t.Errorf("invalid filters sent %d requests", n)
	}
	if res, text := h.call(t, "get_report_summary", map[string]any{"responder": "AI"}); res.IsError {
		t.Fatalf("valid responder refused: %s", text)
	}
	if c := h.recorded(); len(c) != 1 || !strings.Contains(c[0].path, "responder=ai") {
		t.Errorf("calls = %v", c)
	}
}

func TestReportDescriptionsDoNotPromiseMissingFields(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	res, err := h.session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		if tool.Name != "get_report_summary" {
			continue
		}
		d := tool.Description
		for _, want := range []string{"conversationsCreated", "csatResponseRate", "resolvedByAi", "resolvedByHuman", "handoffs",
			"slaMet", "slaBreached", "medianFrtHumanSeconds", "medianFrtAiSeconds", "previousPeriod"} {
			if !strings.Contains(d, want) {
				t.Errorf("description lacks %q", want)
			}
		}
		return
	}
	t.Fatal("get_report_summary missing")
}

func TestSetCustomDomainDoesNotImplyOwnership(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	res, _ := h.session.ListTools(t.Context(), nil)
	for _, tool := range res.Tools {
		if tool.Name == "set_custom_domain" || tool.Name == "verify_custom_domain" {
			d := strings.ToLower(tool.Description)
			if !(strings.Contains(d, "does not prove") || strings.Contains(d, "not proof of ownership")) {
				t.Errorf("%s description must say it does not prove: %q", tool.Name, tool.Description)
			}
		}
	}
}

func TestCreateAwayReasonDescription(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	res, _ := h.session.ListTools(t.Context(), nil)
	for _, tool := range res.Tools {
		if tool.Name == "create_away_reason" && !strings.Contains(tool.Description, "reason_name_taken") {
			t.Errorf("description: %q", tool.Description)
		}
	}
}

func TestUploadLogoNeedsConfirmOnlyWhenReplacing(t *testing.T) {
	dir := t.TempDir()
	png := filepath.Join(dir, "logo.png")
	if err := os.WriteFile(png, []byte("\x89PNG\r\n\x1a\nxx"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		branding string
		confirm  bool
		wantErr  bool
	}{
		{`{"logoUrl":"https://cdn/x.png"}`, false, true},
		{`{"logoUrl":"https://cdn/x.png"}`, true, false},
		{`{"logoUrl":""}`, false, false},
		{`{}`, false, false},
	} {
		h := newHarness(t, Options{Scopes: allScopes, LocalFiles: true})
		h.override = func(w http.ResponseWriter, r *http.Request) bool {
			if r.URL.Path == "/api/v1/branding" && r.Method == http.MethodGet {
				_, _ = w.Write([]byte(c.branding))
				return true
			}
			return false
		}
		res, text := h.call(t, "upload_logo", map[string]any{"path": png, "confirm": c.confirm})
		if res.IsError != c.wantErr {
			t.Errorf("branding=%s confirm=%v: error=%v %s", c.branding, c.confirm, res.IsError, text)
		}
		posted := false
		for _, r := range h.recorded() {
			posted = posted || r.method == http.MethodPost
		}
		if posted == c.wantErr {
			t.Errorf("branding=%s confirm=%v: posted=%v", c.branding, c.confirm, posted)
		}
	}
}

func TestRemoteListConversationsStatusCheck(t *testing.T) {
	check := remoteChecks["list_conversations"]
	args := map[string]any{"status": " Queued"}
	if err := check(args); err != nil || args["status"] != "queued" {
		t.Errorf("%v %v", err, args)
	}
	if err := check(map[string]any{"status": "escalated"}); err == nil {
		t.Error("escalated accepted")
	}
	if err := check(map[string]any{"status": 3}); err == nil {
		t.Error("non-string accepted")
	}
	if err := check(map[string]any{}); err != nil {
		t.Errorf("no status: %v", err)
	}
	if got := fixRemoteDescription("x open, queued, assigned, escalated, snoozed, closed y"); strings.Contains(got, "escalated") {
		t.Errorf("description not fixed: %q", got)
	}
}

func TestPortalToolsFollowTheirScope(t *testing.T) {
	groups := map[string][]string{
		"configure_ai":          {"list_help_articles", "create_help_article", "publish_help_article", "delete_help_article"},
		"manage_inbox_settings": {"list_whatsapp_templates", "create_whatsapp_template", "submit_whatsapp_template", "get_auto_labels", "set_auto_labels"},
		"view_insights":         {"get_savings_summary", "get_savings_settings", "export_report_csv", "export_insights_csv"},
	}
	for scope, tools := range groups {
		names := newHarness(t, Options{Scopes: []string{scope}}).toolNames(t)
		for _, n := range tools {
			if !slices.Contains(names, n) {
				t.Errorf("%s missing with %s", n, scope)
			}
		}
		for other, ots := range groups {
			if other == scope {
				continue
			}
			for _, n := range ots {
				if slices.Contains(names, n) {
					t.Errorf("%s offered with only %s", n, scope)
				}
			}
		}
	}
	ro := newHarness(t, Options{Scopes: allScopes, ReadOnly: true}).toolNames(t)
	for _, n := range []string{"create_help_article", "delete_help_article", "set_auto_labels", "create_whatsapp_template"} {
		if slices.Contains(ro, n) {
			t.Errorf("%s offered read-only", n)
		}
	}
	if !slices.Contains(ro, "list_help_articles") || !slices.Contains(ro, "export_report_csv") {
		t.Error("read-only lost the new reads")
	}
	if slices.Contains(newHarness(t, Options{Scopes: allScopes}).toolNames(t), "update_savings_settings") {
		t.Error("savings settings must stay human-only")
	}
}

// The API lists WhatsApp templates for view_conversations or
// manage_inbox_settings; a key can never hold view_conversations, so a
// chat:read-only key would just get 403s.
func TestChatReadKeyDoesNotSeeWhatsAppTemplates(t *testing.T) {
	names := newHarness(t, Options{Scopes: []string{"chat:read"}}).toolNames(t)
	if slices.Contains(names, "list_whatsapp_templates") {
		t.Error("list_whatsapp_templates offered to a chat:read-only key")
	}
	if !slices.Contains(newHarness(t, Options{Scopes: []string{"manage_inbox_settings"}}).toolNames(t), "list_whatsapp_templates") {
		t.Error("list_whatsapp_templates missing with manage_inbox_settings")
	}
}

func TestPortalConfirmRules(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	for tool, args := range map[string]map[string]any{
		"delete_help_article":       {"articleId": uuidA},
		"unpublish_help_article":    {"articleId": uuidA},
		"publish_help_article":      {"articleId": uuidA},
		"accept_help_article_sync":  {"articleId": uuidA},
		"dismiss_help_article_sync": {"articleId": uuidA},
		"delete_whatsapp_template":  {"templateId": uuidA},
		"submit_whatsapp_template":  {"templateId": uuidA},
		"set_auto_labels":           {"rules": []any{}},
	} {
		if res, _ := h.call(t, tool, args); !res.IsError {
			t.Errorf("%s ran without confirm", tool)
		}
	}
	if n := len(h.recorded()); n != 0 {
		t.Errorf("unconfirmed calls sent %d requests", n)
	}
	// With confirm=true they go through.
	for _, tool := range []string{"publish_help_article", "accept_help_article_sync", "dismiss_help_article_sync"} {
		if res, text := h.call(t, tool, map[string]any{"articleId": uuidA, "confirm": true}); res.IsError {
			t.Errorf("%s refused with confirm: %s", tool, text)
		}
	}
	// Additive and read-back-able writes need none.
	if res, text := h.call(t, "create_help_article", map[string]any{"title": "Refunds", "locale": "en"}); res.IsError {
		t.Errorf("create refused: %s", text)
	}
	// A non-empty list that keeps every current rule needs none (no rules today).
	rule := map[string]any{"category": "billing", "labelId": uuidA}
	if res, text := h.call(t, "set_auto_labels", map[string]any{"rules": []any{rule}}); res.IsError {
		t.Errorf("set_auto_labels with rules refused: %s", text)
	}
}

func TestSetAutoLabelsConfirmsWhenRulesAreDropped(t *testing.T) {
	current := `{"available":true,"rules":[{"category":"billing","labelId":"` + uuidA + `"},{"category":"shipping","labelId":"` + uuidA + `"}]}`
	billing := map[string]any{"category": "billing", "labelId": uuidA}
	shipping := map[string]any{"category": " Shipping ", "labelId": uuidA}
	refunds := map[string]any{"category": "refunds", "labelId": uuidA}
	for _, c := range []struct {
		name    string
		rules   []any
		confirm bool
		wantErr bool
	}{
		{"keeps all", []any{billing, shipping}, false, false},
		{"keeps all and adds", []any{billing, shipping, refunds}, false, false},
		{"fewer", []any{billing}, false, true},
		{"same count, one swapped", []any{billing, refunds}, false, true},
		{"fewer, confirmed", []any{billing}, true, false},
		{"empty", []any{}, false, true},
		{"empty, confirmed", []any{}, true, false},
	} {
		h := newHarness(t, Options{Scopes: allScopes})
		h.override = func(w http.ResponseWriter, r *http.Request) bool {
			if r.Method == http.MethodGet && r.URL.Path == "/api/v1/insights/auto-labels" {
				_, _ = w.Write([]byte(current))
				return true
			}
			return false
		}
		res, text := h.call(t, "set_auto_labels", map[string]any{"rules": c.rules, "confirm": c.confirm})
		if res.IsError != c.wantErr {
			t.Errorf("%s: error=%v %s", c.name, res.IsError, text)
		}
		if c.wantErr && len(c.rules) > 0 && !strings.Contains(text, "confirm") {
			t.Errorf("%s: error should ask for confirm: %s", c.name, text)
		}
		put := false
		for _, r := range h.recorded() {
			put = put || r.method == http.MethodPut
		}
		if put == c.wantErr {
			t.Errorf("%s: put=%v", c.name, put)
		}
	}
}

func TestUpdateHelpArticleKeepsOtherFields(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	h.override = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, uuidA) {
			_, _ = w.Write([]byte(`{"title":"Old","locale":"en","slug":"old","category":"Billing","body":"Body"}`))
			return true
		}
		return false
	}
	if res, text := h.call(t, "update_help_article", map[string]any{"articleId": uuidA, "title": "New"}); res.IsError {
		t.Fatal(text)
	}
	var put recorded
	for _, c := range h.recorded() {
		if c.method == http.MethodPut {
			put = c
		}
	}
	for _, want := range []string{`"title":"New"`, `"slug":"old"`, `"body":"Body"`, `"category":"Billing"`, `"locale":"en"`} {
		if !strings.Contains(put.body, want) {
			t.Errorf("PUT body %s lacks %s", put.body, want)
		}
	}
}

func TestCSVExportsDropTheByteOrderMark(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	h.override = func(w http.ResponseWriter, r *http.Request) bool {
		if strings.HasSuffix(r.URL.Path, "export.csv") {
			_, _ = w.Write([]byte("\xef\xbb\xbfa,b\r\n1,2\r\n"))
			return true
		}
		return false
	}
	res, text := h.call(t, "export_report_csv", map[string]any{"kind": "csat"})
	if res.IsError || strings.HasPrefix(text, "\xef\xbb\xbf") || !strings.Contains(text, "a,b") {
		t.Errorf("error=%v text=%q", res.IsError, text)
	}
	if res, _ := h.call(t, "export_report_csv", map[string]any{"kind": "nonsense"}); !res.IsError {
		t.Error("bad kind accepted")
	}
}

func TestKnowledgeUploadAllowListMatchesBackend(t *testing.T) {
	want := []string{".pdf", ".docx", ".txt", ".text", ".md", ".markdown", ".csv"}
	if !slices.Equal(knowledgeExtensions, want) {
		t.Errorf("knowledgeExtensions = %v, want %v", knowledgeExtensions, want)
	}
	dir := t.TempDir()
	for _, n := range []string{"a.html", "a.htm"} {
		p := filepath.Join(dir, n)
		_ = os.WriteFile(p, []byte("<p>x</p>"), 0o600)
		if _, err := localFile(p, "file", knowledgeExtensions, maxKnowledgeBytes); err == nil {
			t.Errorf("%s accepted", n)
		}
	}
}

func TestReportFiltersFollowTheEndpoint(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	all := map[string]any{"agentId": uuidA, "teamId": uuidB, "widgetId": uuidA, "channel": " WhatsApp "}
	for _, tool := range []string{"get_report_summary", "get_first_response_distribution"} {
		before := len(h.recorded())
		if res, text := h.call(t, tool, all); res.IsError {
			t.Fatalf("%s refused the filters: %s", tool, text)
		}
		got := h.recorded()[before:]
		for _, want := range []string{"agentId=" + uuidA, "teamId=" + uuidB, "widgetId=" + uuidA, "channel=whatsapp"} {
			if len(got) != 1 || !strings.Contains(got[0].path, want) {
				t.Errorf("%s: calls %v lack %s", tool, got, want)
			}
		}
	}
	withGroup := map[string]any{"groupBy": "agent", "widgetId": uuidA, "channel": "web"}
	if res, text := h.call(t, "get_report_breakdown", withGroup); res.IsError {
		t.Errorf("breakdown refused widgetId/channel: %s", text)
	}
	if res, text := h.call(t, "export_report_csv", map[string]any{"kind": "distribution", "teamId": uuidB, "channel": "email"}); res.IsError {
		t.Errorf("export refused filters: %s", text)
	}

	// csat/responses ignores widgetId and channel, so they are refused before sending.
	before := len(h.recorded())
	for _, args := range []map[string]any{{"widgetId": uuidA}, {"channel": "web"}} {
		res, text := h.call(t, "list_csat_responses", args)
		if !res.IsError || !strings.Contains(text, "widgetId or channel") {
			t.Errorf("list_csat_responses %v: error=%v %s", args, res.IsError, text)
		}
	}
	for tool, args := range map[string]map[string]any{
		"get_report_summary":              {"widgetId": "../billing"},
		"get_report_breakdown":            {"groupBy": "team", "channel": "web widget"},
		"export_report_csv":               {"channel": "x&y=1"},
		"get_first_response_distribution": {"agentId": "me"},
	} {
		if res, _ := h.call(t, tool, args); !res.IsError {
			t.Errorf("%s %v accepted", tool, args)
		}
	}
	if n := len(h.recorded()) - before; n != 0 {
		t.Errorf("refused filters sent %d requests", n)
	}
	if res, text := h.call(t, "list_csat_responses", map[string]any{"agentId": uuidA, "teamId": uuidB}); res.IsError {
		t.Errorf("csat refused agentId/teamId: %s", text)
	}
}

func TestCSVExportsReportTruncationAndSize(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	h.override = func(w http.ResponseWriter, r *http.Request) bool {
		switch r.URL.Path {
		case "/api/v1/reports/export.csv":
			w.Header().Set("X-Truncated", "true")
			_, _ = w.Write([]byte("\xef\xbb\xbfa,b\r\n1,2\r\n"))
			return true
		case "/api/v1/insights/export.csv":
			_, _ = w.Write([]byte(strings.Repeat("x", 1<<20+10)))
			return true
		}
		return false
	}
	res, text := h.call(t, "export_report_csv", map[string]any{"kind": "csat"})
	if res.IsError || !strings.HasPrefix(text, "NOTE:") || !strings.Contains(text, "10,000") || !strings.Contains(text, "a,b") {
		t.Errorf("truncated export: error=%v %q", res.IsError, text)
	}
	res, text = h.call(t, "export_insights_csv", map[string]any{})
	if !res.IsError || !strings.Contains(text, "date range") {
		t.Errorf("oversized export: error=%v %q", res.IsError, text)
	}
	names, _ := h.session.ListTools(t.Context(), nil)
	for _, tool := range names.Tools {
		if (tool.Name == "export_report_csv" || tool.Name == "export_insights_csv") && !strings.Contains(tool.Description, "10,000") {
			t.Errorf("%s description doesn't mention the row cap", tool.Name)
		}
	}
}

func TestExportReportCSVRating(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	if res, text := h.call(t, "export_report_csv", map[string]any{"kind": "csat", "rating": 1}); res.IsError {
		t.Fatalf("csat rating refused: %s", text)
	}
	if c := h.recorded(); len(c) != 1 || !strings.Contains(c[0].path, "rating=1") || !strings.Contains(c[0].path, "kind=csat") {
		t.Errorf("calls = %v", c)
	}
	for _, args := range []map[string]any{{"kind": "summary", "rating": 2}, {"rating": 2}, {"kind": "csat", "rating": 6}, {"kind": "csat", "rating": 0}} {
		if res, _ := h.call(t, "export_report_csv", args); !res.IsError {
			t.Errorf("%v accepted", args)
		}
	}
	if n := len(h.recorded()); n != 1 {
		t.Errorf("refused ratings sent %d requests", n-1)
	}
}

func TestOutcomeIgnoresUnderscoresAndCase(t *testing.T) {
	for _, v := range []string{"resolved_by_ai", "ResolvedByAi", "RESOLVED_BY_AI", " resolvedbyai "} {
		got, err := enumValueNoUnderscores("outcome", v, insightOutcomes)
		if err != nil || got != "resolved_by_ai" {
			t.Errorf("%q: %q %v", v, got, err)
		}
	}
	if _, err := enumValueNoUnderscores("outcome", "won", insightOutcomes); err == nil {
		t.Error("won accepted")
	}
	h := newHarness(t, Options{Scopes: allScopes})
	if res, text := h.call(t, "list_insight_conversations", map[string]any{"outcome": "HandedOffUnresolved"}); res.IsError {
		t.Fatalf("PascalCase outcome refused: %s", text)
	}
	if c := h.recorded(); len(c) != 1 || !strings.Contains(c[0].path, "outcome=handed_off_unresolved") {
		t.Errorf("calls = %v", c)
	}
}

// The new portal tools send the verb, path and body the API expects.
func TestPortalToolsSendTheRightRequest(t *testing.T) {
	h := newHarness(t, Options{Scopes: allScopes})
	help := "/api/v1/help-centre/articles"
	wa := "/api/v1/channels/whatsapp/templates"
	cases := []struct {
		tool         string
		args         map[string]any
		method, path string
		bodyHas      []string
	}{
		{"create_help_article", map[string]any{"title": "Refunds", "locale": "en", "body": "# Refunds"}, "POST", help,
			[]string{`"title":"Refunds"`, `"locale":"en"`, `"body":"# Refunds"`}},
		{"publish_help_article", map[string]any{"articleId": uuidA, "confirm": true}, "POST", help + "/" + uuidA + "/publish", nil},
		{"dismiss_help_article_sync", map[string]any{"articleId": uuidA, "confirm": true}, "POST", help + "/" + uuidA + "/sync/dismiss", nil},
		{"create_whatsapp_template", map[string]any{"name": "order_update", "language": "en", "category": " Utility ", "body": "Hi {{1}}"}, "POST", wa,
			[]string{`"category":"utility"`, `"name":"order_update"`}},
		{"submit_whatsapp_template", map[string]any{"templateId": uuidA, "confirm": true}, "POST", wa + "/" + uuidA + "/submit", nil},
		{"delete_whatsapp_template", map[string]any{"templateId": uuidA, "keepOnMeta": true, "confirm": true}, "DELETE", wa + "/" + uuidA + "?keepOnMeta=true", nil},
		{"get_savings_summary", map[string]any{"period": "Previous"}, "GET", "/api/v1/savings/summary?period=previous", nil},
		{"set_auto_labels", map[string]any{"rules": []any{map[string]any{"category": "billing", "labelId": uuidB}}}, "PUT", "/api/v1/insights/auto-labels",
			[]string{`"rules":[{"category":"billing","labelId":"` + uuidB + `"}]`}},
	}
	for _, c := range cases {
		before := len(h.recorded())
		if res, text := h.call(t, c.tool, c.args); res.IsError {
			t.Errorf("%s: %s", c.tool, text)
			continue
		}
		calls := h.recorded()[before:]
		if len(calls) == 0 {
			t.Errorf("%s sent nothing", c.tool)
			continue
		}
		got := calls[len(calls)-1]
		if got.method != c.method || got.path != c.path {
			t.Errorf("%s: %s %s, want %s %s", c.tool, got.method, got.path, c.method, c.path)
		}
		for _, s := range c.bodyHas {
			if !strings.Contains(got.body, s) {
				t.Errorf("%s: body %s lacks %s", c.tool, got.body, s)
			}
		}
	}
}
