package activity

import (
	"fmt"
	"time"
)

func formatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func derefString(s *string) string {
	if s == nil || *s == "" {
		return "-"
	}
	return *s
}

func formatStatus(code *int32) string {
	if code == nil {
		return "-"
	}
	return fmt.Sprintf("%d", *code)
}
