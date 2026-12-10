package erghi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestParseErrorShapes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		header     http.Header
		body       string
		code, msg  string
		fields     map[string][]string
		retryAfter int
		details    map[string]any
		generic    bool
		text       []string // substrings of Error()
	}{
		// The envelope.
		{
			name: "validation", status: 400,
			body: `{"error":"Some fields are invalid.","message":"Some fields are invalid.","code":"validation_failed",
				"errors":{"url":["Must be https."],"name":["Name is required.","Too long."]}}`,
			code: "validation_failed", msg: "Some fields are invalid.",
			fields: map[string][]string{"name": {"Name is required.", "Too long."}, "url": {"Must be https."}},
			text:   []string{"(validation_failed): Some fields are invalid.", "fields: name: Name is required. Too long.; url: Must be https."},
		},
		{
			name: "rate limited", status: 429, header: http.Header{"Retry-After": {"30"}},
			body: `{"error":"Rate limit exceeded","message":"Rate limit exceeded","code":"rate_limited","retryAfter":12}`,
			code: "rate_limited", msg: "Rate limit exceeded", retryAfter: 12, details: map[string]any{"retryAfter": 12.0},
			generic: true, text: []string{"retry after 12s"},
		},
		{
			name: "bare 404 filled by the API", status: 404,
			body: `{"error":"The requested resource was not found.","message":"The requested resource was not found.","code":"not_found"}`,
			code: "not_found", msg: "The requested resource was not found.", generic: true,
		},
		{
			name: "gateway 404", status: 404,
			body: `{"error":"That was not found.","message":"That was not found.","code":"not_found"}`,
			code: "not_found", msg: "That was not found.", generic: true,
		},
		{
			name: "specific not_found", status: 404,
			body: `{"error":"Agent not found.","message":"Agent not found.","code":"not_found"}`,
			code: "not_found", msg: "Agent not found.",
		},
		{
			name: "specific code", status: 404,
			body: `{"error":"Conversation not found.","message":"Conversation not found.","code":"conversation_not_found"}`,
			code: "conversation_not_found", msg: "Conversation not found.",
		},
		{
			name: "extras", status: 403,
			body: `{"error":"This API key needs the chat:read scope.","message":"This API key needs the chat:read scope.","code":"insufficient_scope","requiredScope":"chat:read"}`,
			code: "insufficient_scope", msg: "This API key needs the chat:read scope.", details: map[string]any{"requiredScope": "chat:read"},
		},
		{
			name: "reply engine humanName", status: 409,
			body: `{"error":"Sam has already replied.","message":"Sam has already replied.","code":"human_engaged","humanName":"Sam"}`,
			code: "human_engaged", msg: "Sam has already replied.", details: map[string]any{"humanName": "Sam"},
		},
		{
			name: "500 correlation id", status: 500,
			body: `{"error":"Something went wrong on our side. Please try again.","message":"Something went wrong on our side. Please try again.","code":"internal_error","correlationId":"abc123"}`,
			code: "internal_error", msg: "Something went wrong on our side. Please try again.",
			details: map[string]any{"correlationId": "abc123"}, generic: true, text: []string{"correlation id abc123"},
		},
		{
			name: "message is only the code", status: 409,
			body: `{"error":"already_linked","message":"already_linked","code":"already_linked"}`,
			code: "already_linked", text: []string{"erghi API 409 (already_linked): Conflict"},
		},

		// Older shapes, still served by the current production API.
		{name: "empty 404", status: 404, generic: true, text: []string{"erghi API 404: Not Found"}},
		{name: "empty 429 with header", status: 429, header: http.Header{"Retry-After": {"7"}}, retryAfter: 7, generic: true},
		{
			name: "legacy 429", status: 429, body: `{"error":"Rate limit exceeded","retryAfter":30}`,
			msg: "Rate limit exceeded", retryAfter: 30, details: map[string]any{"retryAfter": 30.0}, generic: true,
		},
		{
			name: "legacy code in error", status: 404, body: `{"error":"site_not_found","message":"Site not found."}`,
			code: "site_not_found", msg: "Site not found.",
		},
		{
			name: "legacy upper-case billing code", status: 404, body: `{"error":"Unknown payment provider.","code":"UNKNOWN_PROVIDER"}`,
			code: "unknown_provider", msg: "Unknown payment provider.",
		},
		{
			name: "legacy upper-case code in error", status: 402,
			body: `{"error":"CONVERSATION_LIMIT_REACHED","message":"Your workspace has reached its monthly conversation limit.","upgradeUrl":"/billing/plans"}`,
			code: "conversation_limit_reached", msg: "Your workspace has reached its monthly conversation limit.",
			details: map[string]any{"upgradeUrl": "/billing/plans"},
		},
		{
			name: "legacy human_name", status: 409,
			body: `{"error":"Sam has already replied.","code":"human_engaged","human_name":"Sam"}`,
			code: "human_engaged", msg: "Sam has already replied.", details: map[string]any{"humanName": "Sam"},
		},
		{
			name: "legacy sentence with code in message", status: 400,
			body: `{"error":"That is a link shortener.","message":"shared_host_not_allowed","code":"shared_host_not_allowed"}`,
			code: "shared_host_not_allowed", msg: "That is a link shortener.",
		},
		{
			name: "ProblemDetails", status: 400,
			body: `{"type":"https://tools.ietf.org/html/rfc9110#section-15.5.1","title":"One or more validation errors occurred.","status":400,"errors":{"Name":["The Name field is required."]},"traceId":"00-x"}`,
			msg:  "One or more validation errors occurred.", fields: map[string][]string{"Name": {"The Name field is required."}},
		},
		{name: "plain string", status: 404, body: "Not found", msg: "Not found", generic: true},
		{name: "proxy HTML page", status: 502, body: "<html><body>Bad Gateway</body></html>", generic: true},

		// The OAuth token endpoint keeps RFC 6749.
		{
			name: "OAuth with envelope fields", status: 401,
			body: `{"error":"invalid_client","error_description":"Invalid client credentials.","message":"Invalid client credentials.","code":"invalid_client"}`,
			code: "invalid_client", msg: "Invalid client credentials.",
		},
		{
			name: "plain RFC 6749", status: 400,
			body: `{"error":"invalid_request","error_description":"The request body is not valid JSON."}`,
			code: "invalid_request", msg: "The request body is not valid JSON.",
		},
		{
			name: "legacy OAuth", status: 400,
			body: `{"error":"unsupported_grant_type","message":"Only 'client_credentials' grant type is supported."}`,
			code: "unsupported_grant_type", msg: "Only 'client_credentials' grant type is supported.",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := parseError(tc.status, tc.header, []byte(tc.body))
			if e.Status != tc.status || e.Code != tc.code || e.Message != tc.msg {
				t.Errorf("got status %d code %q message %q, want %d %q %q", e.Status, e.Code, e.Message, tc.status, tc.code, tc.msg)
			}
			if !reflect.DeepEqual(e.Fields, tc.fields) {
				t.Errorf("fields = %v, want %v", e.Fields, tc.fields)
			}
			if e.RetryAfter != tc.retryAfter {
				t.Errorf("retryAfter = %d, want %d", e.RetryAfter, tc.retryAfter)
			}
			if !reflect.DeepEqual(e.Details, tc.details) {
				t.Errorf("details = %v, want %v", e.Details, tc.details)
			}
			if e.Generic() != tc.generic {
				t.Errorf("generic = %v, want %v", e.Generic(), tc.generic)
			}
			for _, s := range tc.text {
				if !strings.Contains(e.Error(), s) {
					t.Errorf("Error() = %q, lacks %q", e.Error(), s)
				}
			}
		})
	}
}

func TestErrorListsAtMostTenFields(t *testing.T) {
	fields := map[string][]string{}
	for _, k := range strings.Split("a b c d e f g h i j k l", " ") {
		fields[k] = []string{"bad"}
	}
	body, _ := json.Marshal(map[string]any{"error": "Invalid.", "code": "validation_failed", "errors": fields})
	got := parseError(400, nil, body).Error()
	if !strings.Contains(got, "j: bad; and 2 more") || strings.Contains(got, "k: bad") {
		t.Errorf("Error() = %q", got)
	}
}

// tokenErrorServer answers the token exchange with status and body.
func tokenErrorServer(t *testing.T, status int, header http.Header, body string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for k, v := range header {
			w.Header()[k] = v
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL, "secret")
}

func TestTokenExchangeOAuthErrors(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		header     http.Header
		body       string
		code       string
		want       []string
		notWant    string
		retryAfter int
	}{
		{
			name: "rejected key", status: 401,
			body: `{"error":"invalid_client","error_description":"Invalid client credentials.","message":"Invalid client credentials.","code":"invalid_client"}`,
			code: "invalid_client", want: []string{"401 (invalid_client)", "the API key was rejected"},
		},
		{
			name: "bad request", status: 400,
			body: `{"error":"invalid_request","error_description":"The request body is not valid JSON.","message":"The request body is not valid JSON.","code":"invalid_request"}`,
			code: "invalid_request", want: []string{"400 (invalid_request): The request body is not valid JSON."},
			notWant: "invalid_request: invalid_request",
		},
		{
			name: "plain RFC 6749", status: 400,
			body: `{"error":"unsupported_grant_type","error_description":"Only 'client_credentials' grant type is supported."}`,
			code: "unsupported_grant_type", want: []string{"(unsupported_grant_type): Only 'client_credentials'"},
		},
		{
			name: "server error", status: 500,
			body: `{"error":"server_error","error_description":"Authentication configuration missing.","message":"Authentication configuration missing.","code":"server_error"}`,
			code: "server_error", want: []string{"500 (server_error): Authentication configuration missing."},
		},
		{
			name: "gateway rate limit", status: 429, header: http.Header{"Retry-After": {"9"}},
			body: `{"error":"Rate limit exceeded","message":"Rate limit exceeded","code":"rate_limited","retryAfter":9}`,
			code: "rate_limited", want: []string{"retry after 9s"}, retryAfter: 9,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tokenErrorServer(t, tc.status, tc.header, tc.body)
			_, err := c.Token(context.Background())
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Code != tc.code || apiErr.RetryAfter != tc.retryAfter {
				t.Fatalf("err = %#v, want code %q", err, tc.code)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("Error() = %q, lacks %q", err.Error(), w)
				}
			}
			if tc.notWant != "" && strings.Contains(err.Error(), tc.notWant) {
				t.Errorf("Error() = %q contains %q", err.Error(), tc.notWant)
			}
		})
	}
}

func TestDoReadsRetryAfterHeader(t *testing.T) {
	_, srv := newFakeAPI(t, "configure_ai")
	c := newTestClient(t, srv.URL, "secret")
	_, err := c.Do(context.Background(), http.MethodGet, "/limited", nil, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 429 || apiErr.Code != "rate_limited" || apiErr.RetryAfter != 4 {
		t.Fatalf("err = %#v", err)
	}
}
