package erghi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// APIError is a non-2xx answer from the API.
//
// The API answers every error with one envelope:
// { error: <sentence>, message: <same sentence>, code: <snake_case>, errors?, ...camelCase extras }.
// Older servers used other shapes ({ error: "<code>", message }, upper-case
// billing codes, ProblemDetails, empty bodies), and the OAuth token endpoint
// keeps RFC 6749 ({ error: "<oauth code>", error_description, message, code }).
// parseError reads all of them into the same fields, so callers branch on Code
// and show Message.
type APIError struct {
	Status int
	// Code is the machine code, lower snake_case ("" when the body had none).
	Code string
	// Message is the human sentence, safe to show to a user.
	Message string
	// Fields holds per-field validation messages (the envelope's "errors").
	Fields map[string][]string
	// RetryAfter is how many seconds to wait before retrying (0 when unknown),
	// from the body's retryAfter or the Retry-After header.
	RetryAfter int
	// Details holds the envelope's other top-level fields (limit, maxBytes,
	// requiredScope, humanName, correlationId, ...), with any legacy
	// snake_case key converted to camelCase.
	Details map[string]any

	generic bool
}

// maxFieldErrors caps how many fields Error() lists.
const maxFieldErrors = 10

func (e *APIError) Error() string {
	var b strings.Builder
	msg := e.Message
	if msg == "" {
		msg = http.StatusText(e.Status)
	}
	if e.Code != "" {
		fmt.Fprintf(&b, "erghi API %d (%s): %s", e.Status, e.Code, msg)
	} else {
		fmt.Fprintf(&b, "erghi API %d: %s", e.Status, msg)
	}
	if len(e.Fields) > 0 {
		names := make([]string, 0, len(e.Fields))
		for k := range e.Fields {
			names = append(names, k)
		}
		sort.Strings(names)
		parts := make([]string, 0, len(names))
		for i, k := range names {
			if i == maxFieldErrors {
				parts = append(parts, fmt.Sprintf("and %d more", len(names)-maxFieldErrors))
				break
			}
			parts = append(parts, k+": "+strings.Join(e.Fields[k], " "))
		}
		b.WriteString(" | fields: " + strings.Join(parts, "; "))
	}
	if e.RetryAfter > 0 {
		fmt.Fprintf(&b, " | retry after %ds", e.RetryAfter)
	}
	if id := e.Detail("correlationId"); id != "" {
		b.WriteString(" | correlation id " + id)
	}
	return b.String()
}

// Detail returns an extra field as text ("" when absent or not a scalar).
func (e *APIError) Detail(key string) string {
	switch v := e.Details[key].(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

// Generic reports whether the answer said nothing beyond its status: an empty
// body, or only the status's default code with a stock sentence. The API fills
// a bare failure (an unknown route, a bodiless NotFound()) with exactly that, so
// a generic 404 is still how an older server answers a route it doesn't have.
func (e *APIError) Generic() bool { return e.generic }

var (
	snakeCode = regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z0-9]+)*$`)
	upperCode = regexp.MustCompile(`^[A-Z][A-Z0-9]*(_[A-Z0-9]+)+$`)
)

// isCode reports whether s looks like a machine code rather than a sentence.
func isCode(s string) bool { return snakeCode.MatchString(s) || upperCode.MatchString(s) }

// normalizeCode lower-cases the legacy upper-case billing codes
// (PROVIDER_NOT_CONFIGURED, CONVERSATION_LIMIT_REACHED, ...).
func normalizeCode(s string) string {
	if upperCode.MatchString(s) {
		return strings.ToLower(s)
	}
	return s
}

// defaultCodes are the codes the API and gateway give a failure that has
// nothing more specific to say.
var defaultCodes = map[int][]string{
	400: {"bad_request"}, 401: {"unauthorized"}, 402: {"payment_required"}, 403: {"forbidden"},
	404: {"not_found"}, 405: {"method_not_allowed"}, 409: {"conflict"},
	413: {"payload_too_large", "file_too_large"}, 415: {"unsupported_media_type"},
	422: {"unprocessable_entity"}, 429: {"rate_limited"}, 500: {"internal_error"},
	502: {"bad_gateway"}, 503: {"service_unavailable"}, 504: {"service_unavailable"},
}

// stockMessages are the API's and the gateway's default sentences, compared
// lower-cased without a trailing full stop.
var stockMessages = map[string]bool{
	"authentication is required. sign in again or send a valid token": true,
	"you do not have permission to do this":                           true,
	"the requested resource was not found":                            true,
	"that http method is not allowed on this endpoint":                true,
	"the request is too large":                                        true,
	"that content type is not supported by this endpoint":             true,
	"rate limit exceeded":                                             true,
	"something went wrong on our side. please try again":              true,
	"the request could not be completed":                              true,
	"something went wrong. please try again":                          true,
	"the request could not be processed":                              true,
	"you need to sign in to do that":                                  true,
	"you do not have permission to do that":                           true,
	"that was not found":                                              true,
	"too many requests. please slow down and try again shortly":       true,
	"the service is temporarily unavailable. please try again":        true,
}

func isStock(status int, msg string) bool {
	m := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(msg)), ".")
	return m == "" || stockMessages[m] || m == strings.ToLower(http.StatusText(status))
}

// reservedKeys are envelope, OAuth and ProblemDetails fields that are not extras.
var reservedKeys = map[string]bool{
	"error": true, "message": true, "code": true, "errors": true, "error_description": true,
	"title": true, "detail": true, "status": true, "type": true, "instance": true, "traceId": true,
}

func parseError(status int, header http.Header, raw []byte) *APIError {
	e := &APIError{Status: status}
	trimmed := strings.TrimSpace(string(raw))

	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		// Not a JSON object: an empty body, a plain string, or a proxy's page.
		if trimmed != "" && len(trimmed) < 300 && !strings.HasPrefix(trimmed, "<") {
			e.Message = trimmed
		}
		e.RetryAfter = retryAfterHeader(header)
		e.generic = isStock(status, e.Message)
		return e
	}

	str := func(key string) string {
		var s string
		if v, ok := top[key]; ok && json.Unmarshal(v, &s) == nil {
			return strings.TrimSpace(s)
		}
		return ""
	}
	errText, code := str("error"), str("code")
	if code == "" && isCode(errText) {
		// Legacy { error: "<code>", message } and the OAuth token endpoint.
		code = errText
	}
	e.Code = normalizeCode(code)

	// The human text is the first candidate that isn't a machine code; failing
	// that, the first one that at least differs from the code.
	candidates := []string{errText, str("message"), str("error_description"), str("detail"), str("title")}
	for _, c := range candidates {
		if c != "" && !isCode(c) {
			e.Message = c
			break
		}
	}
	if e.Message == "" {
		for _, c := range candidates {
			if c != "" && c != code {
				e.Message = c
				break
			}
		}
	}

	if v, ok := top["errors"]; ok {
		e.Fields = parseFieldErrors(v)
	}
	for k, v := range top {
		if reservedKeys[k] {
			continue
		}
		var val any
		if json.Unmarshal(v, &val) != nil {
			continue
		}
		if e.Details == nil {
			e.Details = map[string]any{}
		}
		e.Details[camelCase(k)] = val
	}
	switch v := e.Details["retryAfter"].(type) {
	case float64:
		e.RetryAfter = int(v)
	case string:
		e.RetryAfter, _ = strconv.Atoi(v)
	}
	if e.RetryAfter <= 0 {
		e.RetryAfter = retryAfterHeader(header)
	}

	defaultCode := e.Code == ""
	for _, c := range defaultCodes[status] {
		defaultCode = defaultCode || e.Code == c
	}
	e.generic = defaultCode && len(e.Fields) == 0 && isStock(status, e.Message)
	return e
}

// parseFieldErrors reads { field: [messages] } (or { field: "message" }).
func parseFieldErrors(raw json.RawMessage) map[string][]string {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil || len(m) == 0 {
		return nil
	}
	out := make(map[string][]string, len(m))
	for k, v := range m {
		switch x := v.(type) {
		case string:
			out[k] = []string{x}
		case []any:
			for _, item := range x {
				if s, ok := item.(string); ok {
					out[k] = append(out[k], s)
				}
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func retryAfterHeader(h http.Header) int {
	if h == nil {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimSpace(h.Get("Retry-After")))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// camelCase turns a legacy snake_case key (human_name) into camelCase (humanName).
func camelCase(k string) string {
	if !strings.Contains(k, "_") {
		return k
	}
	parts := strings.Split(k, "_")
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	return b.String()
}
