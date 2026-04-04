package report

import (
	"testing"
	"time"

	"github.com/mojek/aw-cli/internal/api"
)

func TestHourlyBreakdown(t *testing.T) {
	// Use local timezone so .Local() in HourlyBreakdown is a no-op
	local := time.Now().Location()
	events := []api.Event{
		{
			Timestamp: time.Date(2026, 4, 4, 9, 0, 0, 0, local),
			Duration:  30 * time.Minute,
			Data:      map[string]any{"app": "Firefox"},
		},
		{
			Timestamp: time.Date(2026, 4, 4, 9, 30, 0, 0, local),
			Duration:  30 * time.Minute,
			Data:      map[string]any{"app": "Terminal"},
		},
		{
			Timestamp: time.Date(2026, 4, 4, 10, 0, 0, 0, local),
			Duration:  15 * time.Minute,
			Data:      map[string]any{"app": "Code"},
		},
	}

	breakdown := HourlyBreakdown(events)

	if breakdown[9] != 60*time.Minute {
		t.Errorf("hour 9 = %v, want 1h", breakdown[9])
	}
	if breakdown[10] != 15*time.Minute {
		t.Errorf("hour 10 = %v, want 15m", breakdown[10])
	}
	if breakdown[8] != 0 {
		t.Errorf("hour 8 = %v, want 0", breakdown[8])
	}
}
