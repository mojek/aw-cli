package report

import (
	"testing"
	"time"
	"github.com/mojek/aw-cli/internal/api"
)

func TestBuildReport(t *testing.T) {
	catEvents := []api.Event{
		{Duration: 90 * time.Minute, Data: map[string]any{"$category": []any{"Work", "Programming"}}},
		{Duration: 30 * time.Minute, Data: map[string]any{"$category": []any{"Media", "Social"}}},
	}
	titleEvents := []api.Event{
		{Duration: 60 * time.Minute, Data: map[string]any{"title": "VS Code"}},
		{Duration: 30 * time.Minute, Data: map[string]any{"title": "Firefox"}},
	}
	appEvents := []api.Event{
		{Duration: 70 * time.Minute, Data: map[string]any{"app": "code"}},
		{Duration: 50 * time.Minute, Data: map[string]any{"app": "firefox"}},
	}
	resultMap := map[string][]api.Event{"cat_events": catEvents, "titles": titleEvents, "apps": appEvents}
	tr := api.TimeRange{Start: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC), Stop: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)}
	rpt := BuildFromQueryMap(resultMap, tr, 10)
	if len(rpt.Categories) != 2 { t.Fatalf("Categories = %d, want 2", len(rpt.Categories)) }
	if rpt.Categories[0].Key != "Work > Programming" { t.Errorf("Categories[0].Key = %s", rpt.Categories[0].Key) }
	if rpt.Categories[0].Duration != 90*time.Minute { t.Errorf("Categories[0].Duration = %v", rpt.Categories[0].Duration) }
	if len(rpt.Titles) != 2 { t.Errorf("Titles = %d", len(rpt.Titles)) }
	if rpt.Total != 120*time.Minute { t.Errorf("Total = %v, want 2h", rpt.Total) }
}

func TestBuildReportWithLimit(t *testing.T) {
	events := make([]api.Event, 20)
	for i := range events { events[i] = api.Event{Duration: time.Duration(i) * time.Minute, Data: map[string]any{"$category": []any{"Cat"}}} }
	resultMap := map[string][]api.Event{"cat_events": events, "titles": nil, "apps": nil}
	tr := api.TimeRange{Start: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC), Stop: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)}
	rpt := BuildFromQueryMap(resultMap, tr, 5)
	if len(rpt.Categories) != 5 { t.Errorf("Categories = %d, want 5 (limited)", len(rpt.Categories)) }
}

func TestEmptyReport(t *testing.T) {
	resultMap := map[string][]api.Event{}
	tr := api.TimeRange{Start: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC), Stop: time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC)}
	rpt := BuildFromQueryMap(resultMap, tr, 10)
	if rpt.Total != 0 { t.Errorf("Total = %v, want 0", rpt.Total) }
	if len(rpt.Categories) != 0 { t.Errorf("Categories = %d, want 0", len(rpt.Categories)) }
}
