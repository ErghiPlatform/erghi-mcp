package tools

import (
	"fmt"
	"strings"
)

// Filter values the API understands, taken from its C# enums
// (ConversationStatus, InsightSentiment, InsightOutcome, the report
// dimensions). The API ignores a status it does not know and returns every
// conversation, which looks like a working filter, so they are checked here.
var (
	conversationStatuses = []string{"open", "assigned", "resolved", "closed", "queued", "snoozed"}
	responderValues      = []string{"all", "ai", "human"}
	breakdownGroups      = []string{"agent", "team", "channel", "widget", "label"}
	insightSentiments    = []string{"positive", "neutral", "negative"}
	insightOutcomes      = []string{"resolved_by_ai", "resolved_by_agent", "handed_off_unresolved", "abandoned", "spam_or_empty"}
	workforceGroups      = []string{"agent", "team", "day", "agent_day"}
	socialCategories     = []string{"question", "complaint", "praise", "spam", "scam_impersonation", "abuse", "other"}
)

// enumValue checks an optional enum-like filter, ignoring case and spaces, and
// returns the canonical lower-case value. An empty value means "no filter".
func enumValue(name, v string, allowed []string) (string, error) {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "" {
		return "", nil
	}
	for _, a := range allowed {
		if v == a {
			return v, nil
		}
	}
	hint := ""
	if name == "status" && v == "pending" {
		hint = " (the inbox's Pending tab is queued)"
	}
	return "", fmt.Errorf("%s must be one of %s, got %q%s", name, strings.Join(allowed, ", "), v, hint)
}

func (f insightFilter) validate() error {
	if _, err := enumValue("sentiment", f.Sentiment, insightSentiments); err != nil {
		return err
	}
	_, err := enumValue("outcome", f.Outcome, insightOutcomes)
	return err
}
