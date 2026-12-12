package dashboard

import (
	"fmt"
	"strings"

	domain "link_or_die/internal/domains/dashboard"
)

type chartSegment struct {
	count int
	color string
}

func healthChart(s domain.Stats) string {
	return conicGradient([]chartSegment{
		{s.Alive, "var(--success)"},
		{s.Flaky, "var(--warning)"},
		{s.Dead, "var(--danger)"},
		{s.Pending, "var(--pending)"},
	})
}

func coverageChart(s domain.Stats) string {
	return conicGradient([]chartSegment{
		{s.InCollections, "var(--accent)"},
		{s.Uncollected, "var(--uncollected)"},
	})
}

func conicGradient(segments []chartSegment) string {
	total := 0
	for _, segment := range segments {
		total += segment.count
	}
	if total == 0 {
		return "conic-gradient(var(--surface-2) 0 100%)"
	}

	var b strings.Builder
	b.WriteString("conic-gradient(")

	start := 0.0
	for i, segment := range segments {
		end := start + float64(segment.count)/float64(total)*100
		fmt.Fprintf(&b, "%s %.2f%% %.2f%%", segment.color, start, end)
		if i < len(segments)-1 {
			b.WriteString(", ")
		}
		start = end
	}

	b.WriteString(")")
	return b.String()
}

func alivePercent(s domain.Stats) int {
	if s.Total == 0 {
		return 0
	}
	return (s.Alive*100 + s.Total/2) / s.Total
}

func atRisk(s domain.Stats) int {
	return s.Flaky + s.Dead
}
