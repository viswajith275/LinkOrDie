package activity

import (
	"fmt"
	"time"

	domain "link_or_die/internal/domains/links"
)

func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func formatStatus(code *int32) string {
	if code == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *code)
}

func stateClass(state string) string {
	switch state {
	case "alive", "flaky", "dead", "pending":
		return "badge badge--" + state
	default:
		return "badge"
	}
}

func outcomeClass(outcome string) string {
	o := domain.Outcome(outcome)
	switch {
	case o.IsSuccess():
		return "log-dot log-dot--ok"
	case o.IsBlocked():
		return "log-dot log-dot--warn"
	default:
		return "log-dot log-dot--bad"
	}
}

func formatOutcome(outcome string) string {
	switch domain.Outcome(outcome) {
	case domain.OutcomeOK:
		return "OK"
	case domain.OutcomeRedirectOK:
		return "Redirect"
	case domain.OutcomeBlocked:
		return "Blocked"
	case domain.OutcomeNotFound:
		return "Not found"
	case domain.OutcomeGone:
		return "Gone"
	case domain.OutcomeDNSFailure:
		return "DNS failure"
	case domain.OutcomeServerError:
		return "Server error"
	case domain.OutcomeTimeout:
		return "Timeout"
	case domain.OutcomeConnRefused:
		return "Connection refused"
	case domain.OutcomeTLSError:
		return "TLS error"
	case domain.OutcomeRedirectLoop:
		return "Redirect loop"
	case domain.OutcomeOtherError:
		return "Other error"
	default:
		return string(outcome)
	}
}
