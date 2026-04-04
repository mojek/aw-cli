package report

import (
	"time"

	"github.com/mojek/aw-cli/internal/api"
)

// HourlyBreakdown returns a map of hour (0-23) to total duration in that hour.
func HourlyBreakdown(events []api.Event) map[int]time.Duration {
	hours := make(map[int]time.Duration)

	for _, e := range events {
		start := e.Timestamp.Local()
		end := start.Add(e.Duration)

		// Walk through each hour the event spans
		current := start
		for current.Before(end) {
			hour := current.Hour()
			nextHour := time.Date(current.Year(), current.Month(), current.Day(), hour+1, 0, 0, 0, current.Location())

			if nextHour.After(end) {
				hours[hour] += end.Sub(current)
			} else {
				hours[hour] += nextHour.Sub(current)
			}
			current = nextHour
		}
	}

	return hours
}
