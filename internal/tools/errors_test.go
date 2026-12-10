package tools

import (
	"net/http"
	"strings"
	"testing"
)

// The API's error envelope reaches the model as readable text: the human
// sentence, the code, field errors, how long to wait, and a hint chosen by code.
func TestErrorEnvelopeInToolResults(t *testing.T) {
	h := newHarness(t, Options{Scopes: []string{"manage_inbox_settings", "manage_workforce", "moderate_social"}})
	var status int
	var header http.Header
	var body string
	h.override = func(w http.ResponseWriter, r *http.Request) bool {
		for k, v := range header {
			w.Header()[k] = v
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
		return true
	}
	for _, tc := range []struct {
		name    string
		tool    string
		args    map[string]any
		status  int
		header  http.Header
		body    string
		want    []string
		notWant []string
	}{
		{
			name: "validation", tool: "create_team", args: map[string]any{"name": ""}, status: 400,
			body: `{"error":"Some fields are invalid.","message":"Some fields are invalid.","code":"validation_failed","errors":{"name":["Name is required."]}}`,
			want: []string{"(validation_failed): Some fields are invalid.", "name: Name is required."},
		},
		{
			name: "rate limited", tool: "list_teams", status: 429, header: http.Header{"Retry-After": {"12"}},
			body: `{"error":"Rate limit exceeded","message":"Rate limit exceeded","code":"rate_limited","retryAfter":12}`,
			want: []string{"(rate_limited)", "retry after 12s", "wait 12 seconds"},
		},
		{
			name: "missing scope names it", tool: "list_teams", status: 403,
			body: `{"error":"This API key needs the chat:read scope.","message":"This API key needs the chat:read scope.","code":"insufficient_scope","requiredScope":"chat:read"}`,
			want: []string{"(insufficient_scope)", "missing the chat:read scope"},
		},
		{
			name: "plan, not scope", tool: "list_teams", status: 403,
			body: `{"error":"Automation rules are not included in the Free plan.","message":"Automation rules are not included in the Free plan.","code":"plan_automations_required"}`,
			want: []string{"not included in the Free plan", "plan doesn't include this"}, notWant: []string{"scope"},
		},
		{
			name: "specific 403 gets no scope hint", tool: "list_teams", status: 403,
			body: `{"error":"API keys cannot call this endpoint.","message":"API keys cannot call this endpoint.","code":"api_key_not_allowed"}`,
			want: []string{"(api_key_not_allowed): API keys cannot call this endpoint."}, notWant: []string{"missing the"},
		},
		{
			name: "legacy empty 403 keeps the scope hint", tool: "list_teams", status: 403,
			want: []string{"erghi API 403: Forbidden", "missing the scope this action needs"},
		},
		{
			name: "envelope 404 from an older-feature route", tool: "create_away_reason",
			args: map[string]any{"name": "x", "reassignChats": false}, status: 404,
			body: `{"error":"The requested resource was not found.","message":"The requested resource was not found.","code":"not_found"}`,
			want: []string{"doesn't support workforce management yet"},
		},
		{
			name: "envelope 404 for a comment", tool: "hide_social_comment", args: map[string]any{"commentId": uuidA}, status: 404,
			body: `{"error":"The requested resource was not found.","message":"The requested resource was not found.","code":"not_found"}`,
			want: []string{"comment not found"},
		},
		{
			name: "social hint by code", tool: "reply_to_social_comment",
			args: map[string]any{"commentId": uuidA, "text": "hi", "confirm": true}, status: 409,
			body: `{"error":"Reconnect this account to moderate its comments.","message":"Reconnect this account to moderate its comments.","code":"needs_reauth"}`,
			want: []string{"(needs_reauth): Reconnect this account", "reconnect the account in the Erghi dashboard"},
		},
		{
			name: "legacy upper-case code", tool: "list_teams", status: 402,
			body: `{"error":"CONVERSATION_LIMIT_REACHED","message":"Your workspace has reached its monthly conversation limit."}`,
			want: []string{"402 (conversation_limit_reached): Your workspace has reached its monthly conversation limit."},
		},
		{
			name: "server error shows correlation id", tool: "list_teams", status: 500,
			body: `{"error":"Something went wrong on our side. Please try again.","message":"Something went wrong on our side. Please try again.","code":"internal_error","correlationId":"c-42"}`,
			want: []string{"(internal_error)", "correlation id c-42"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, header, body = tc.status, tc.header, tc.body
			args := tc.args
			if args == nil {
				args = map[string]any{}
			}
			res, text := h.call(t, tc.tool, args)
			if !res.IsError {
				t.Fatalf("%s: expected an error, got %q", tc.tool, text)
			}
			for _, w := range tc.want {
				if !strings.Contains(text, w) {
					t.Errorf("%q lacks %q", text, w)
				}
			}
			for _, w := range tc.notWant {
				if strings.Contains(text, w) {
					t.Errorf("%q contains %q", text, w)
				}
			}
		})
	}
}
