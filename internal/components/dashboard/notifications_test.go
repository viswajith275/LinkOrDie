package dashboard

import (
	"testing"

	domain "link_or_die/internal/domains/dashboard"
)

func TestNotificationVerb(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want string
	}{
		{"pending", "alive", "passed its first check"},
		{"dead", "alive", "recovered"},
		{"flaky", "alive", "is healthy again"},
		{"alive", "flaky", "became unstable"},
		{"alive", "dead", "went down"},
	}

	for _, tc := range cases {
		n := domain.Notification{FromState: tc.from, ToState: tc.to}
		if got := notificationVerb(n); got != tc.want {
			t.Fatalf("notificationVerb(%q → %q) = %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}
