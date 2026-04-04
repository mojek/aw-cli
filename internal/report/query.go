package report

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"github.com/mojek/aw-cli/internal/api"
)

func BuildQuery(hostname string, categories []api.CategoryClass) string {
	lines := []string{
		fmt.Sprintf(`events = flood(query_bucket(find_bucket("aw-watcher-window_%s")));`, hostname),
		fmt.Sprintf(`not_afk = flood(query_bucket(find_bucket("aw-watcher-afk_%s")));`, hostname),
		`not_afk = filter_keyvals(not_afk, "status", ["not-afk"]);`,
		`events = filter_period_intersect(events, not_afk);`,
	}
	if len(categories) > 0 {
		classesStr := formatCategories(categories)
		lines = append(lines, fmt.Sprintf("events = categorize(events, %s);", classesStr))
	}
	lines = append(lines,
		`title_events = sort_by_duration(merge_events_by_keys(events, ["app", "title"]));`,
		`app_events = sort_by_duration(merge_events_by_keys(title_events, ["app"]));`,
		`cat_events = sort_by_duration(merge_events_by_keys(events, ["$category"]));`,
		`RETURN = {"cat_events": cat_events, "titles": title_events, "apps": app_events};`,
	)
	return strings.Join(lines, "\n")
}

func BuildQueryFiltered(hostname string, categories []api.CategoryClass, filterCategory string) string {
	lines := []string{
		fmt.Sprintf(`events = flood(query_bucket(find_bucket("aw-watcher-window_%s")));`, hostname),
		fmt.Sprintf(`not_afk = flood(query_bucket(find_bucket("aw-watcher-afk_%s")));`, hostname),
		`not_afk = filter_keyvals(not_afk, "status", ["not-afk"]);`,
		`events = filter_period_intersect(events, not_afk);`,
	}
	if len(categories) > 0 {
		classesStr := formatCategories(categories)
		lines = append(lines, fmt.Sprintf("events = categorize(events, %s);", classesStr))
	}
	parts := strings.Split(filterCategory, " > ")
	partsJSON, _ := json.Marshal([][]string{parts})
	lines = append(lines, fmt.Sprintf(`events = filter_keyvals(events, "$category", %s);`, string(partsJSON)))
	lines = append(lines,
		`title_events = sort_by_duration(merge_events_by_keys(events, ["app", "title"]));`,
		`app_events = sort_by_duration(merge_events_by_keys(title_events, ["app"]));`,
		`cat_events = sort_by_duration(merge_events_by_keys(events, ["$category"]));`,
		`RETURN = {"cat_events": cat_events, "titles": title_events, "apps": app_events};`,
	)
	return strings.Join(lines, "\n")
}

func formatCategories(categories []api.CategoryClass) string {
	var entries []string
	for _, c := range categories {
		nameJSON, err := json.Marshal(c.Name)
		if err != nil { continue }
		ruleJSON, err := json.Marshal(c.Rule)
		if err != nil { continue }
		entries = append(entries, fmt.Sprintf("[%s, %s]", string(nameJSON), string(ruleJSON)))
	}
	result := "[" + strings.Join(entries, ", ") + "]"
	result = regexp.MustCompile(`\\\\`).ReplaceAllString(result, `\`)
	return result
}
