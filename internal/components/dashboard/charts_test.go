package dashboard

import (
	"testing"

	domain "link_or_die/internal/domains/dashboard"
)

func TestConicGradient(t *testing.T) {
	got := conicGradient([]chartSegment{{1, "#a"}, {3, "#b"}})
	want := "conic-gradient(#a 0.00% 25.00%, #b 25.00% 100.00%)"
	if got != want {
		t.Fatalf("conicGradient = %q, want %q", got, want)
	}

	if got := conicGradient(nil); got != "conic-gradient(var(--surface-2) 0 100%)" {
		t.Fatalf("empty gradient = %q", got)
	}
}

func TestAlivePercent(t *testing.T) {
	cases := []struct {
		total int
		alive int
		want  int
	}{
		{0, 0, 0},
		{3, 1, 33},
		{3, 2, 67},
	}
	for _, tc := range cases {
		stats := domain.Stats{Total: tc.total, Alive: tc.alive}
		if got := alivePercent(stats); got != tc.want {
			t.Fatalf("alivePercent(%d/%d) = %d, want %d", tc.alive, tc.total, got, tc.want)
		}
	}
}
