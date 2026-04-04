package report

import (
	"fmt"
	"strings"
	"time"
	"github.com/mojek/aw-cli/internal/api"
)

type ReportEntry struct {
	Key      string
	Duration time.Duration
	Category []string
}

type Report struct {
	Period     api.TimeRange
	Categories []ReportEntry
	Titles     []ReportEntry
	Apps       []ReportEntry
	Total      time.Duration
	TotalCount int
}

func BuildFromQueryMap(resultMap map[string][]api.Event, tr api.TimeRange, limit int) Report {
	rpt := Report{Period: tr}
	rpt.Categories = eventsToEntries(resultMap["cat_events"], "$category", limit)
	rpt.Titles = eventsToEntries(resultMap["titles"], "title", limit)
	rpt.Apps = eventsToEntries(resultMap["apps"], "app", limit)
	rpt.TotalCount = len(resultMap["cat_events"])
	for _, e := range resultMap["cat_events"] { rpt.Total += e.Duration }
	return rpt
}

func eventsToEntries(events []api.Event, keyField string, limit int) []ReportEntry {
	if events == nil { return nil }
	entries := make([]ReportEntry, 0, len(events))
	for _, e := range events {
		entry := ReportEntry{Duration: e.Duration}
		if keyField == "$category" {
			entry.Category = extractCategory(e.Data["$category"])
			entry.Key = strings.Join(entry.Category, " > ")
		} else {
			if v, ok := e.Data[keyField]; ok { entry.Key = fmt.Sprintf("%v", v) }
		}
		entries = append(entries, entry)
	}
	if limit > 0 && len(entries) > limit { entries = entries[:limit] }
	return entries
}

func extractCategory(v any) []string {
	switch cat := v.(type) {
	case []any:
		parts := make([]string, len(cat))
		for i, c := range cat { parts[i] = fmt.Sprintf("%v", c) }
		return parts
	case []string: return cat
	case string: return strings.Split(cat, " > ")
	default: return []string{"Uncategorized"}
	}
}
