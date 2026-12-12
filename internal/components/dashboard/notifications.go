package dashboard

import (
	"fmt"
	"time"

	domain "link_or_die/internal/domains/dashboard"
)

// notificationClass picks the visual treatment, including the special
// resurrection entrance animation.
func notificationClass(n domain.Notification) string {
	switch {
	case n.FromState == "dead" && n.ToState == "alive":
		return "notif notif--resurrected"
	case n.ToState == "dead":
		return "notif notif--dead"
	case n.ToState == "flaky":
		return "notif notif--flaky"
	case n.ToState == "alive":
		return "notif notif--alive"
	default:
		return "notif"
	}
}

// IsNotableTransition reports whether a transition is a real health change.
// A link's first successful check (pending → alive) is initialization, not a recovery.
func IsNotableTransition(from, to string) bool {
	return from != to && !(from == "pending" && to == "alive")
}

func notificationSymbol(n domain.Notification) string {
	switch {
	case n.FromState == "dead" && n.ToState == "alive":
		return "↑"
	case n.ToState == "dead":
		return "!"
	case n.ToState == "flaky":
		return "~"
	case n.ToState == "alive":
		return "✓"
	default:
		return "…"
	}
}

func notificationVerb(n domain.Notification) string {
	switch {
	case n.FromState == "pending" && n.ToState == "alive":
		return "passed its first check"
	case n.FromState == "dead" && n.ToState == "alive":
		return "recovered"
	case n.ToState == "dead":
		return "went down"
	case n.ToState == "flaky":
		return "became unstable"
	case n.ToState == "alive":
		return "is healthy again"
	case n.ToState == "pending":
		return "is pending its first check"
	default:
		return "changed status"
	}
}

func stateClass(state string) string {
	switch state {
	case "alive", "flaky", "dead", "pending":
		return "badge badge--" + state
	default:
		return "badge"
	}
}

func formatWhen(t time.Time) string {
	return t.Local().Format("Jan 2 · 15:04")
}

// relativeWhen keeps the always-visible notification line short.
func relativeWhen(t time.Time) string {
	elapsed := time.Since(t)
	switch {
	case elapsed < time.Minute:
		return "just now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm ago", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(elapsed.Hours()))
	case elapsed < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(elapsed.Hours()/24))
	default:
		return formatWhen(t)
	}
}
