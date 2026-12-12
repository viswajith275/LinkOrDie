package landing

import (
	"fmt"
	"strconv"
	"time"
)

// Timings mirrors the runtime monitoring configuration so the landing page
// shows this deployment's real cadence instead of hard-coded guesses.
type Timings struct {
	CheckTimeout time.Duration
	MaxRedirects int
	FlakyAfter   int
	DeadAfter    int
	PendingEvery time.Duration
	AliveEvery   time.Duration
	FlakyEvery   time.Duration
	DeadEvery    time.Duration
	BlockedEvery time.Duration
}

func humanDuration(d time.Duration) string {
	switch {
	case d <= 0:
		return "immediately"
	case d < time.Minute:
		return plural(int(d.Round(time.Second).Seconds()), "second")
	case d < time.Hour:
		return plural(int(d.Round(time.Minute).Minutes()), "minute")
	case d < 48*time.Hour:
		return plural(int(d.Round(time.Hour).Hours()), "hour")
	default:
		return plural(int(d.Round(24*time.Hour).Hours()/24), "day")
	}
}

func plural(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

func itoa(n int) string {
	return strconv.Itoa(n)
}
