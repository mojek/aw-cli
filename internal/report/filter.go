package report

import "strings"

func FilterCategories(rpt Report, prefix string) Report {
	parts := strings.Split(prefix, " > ")
	filtered := rpt
	filtered.Categories = nil
	for _, entry := range rpt.Categories {
		if matchesPrefix(entry.Category, parts) { filtered.Categories = append(filtered.Categories, entry) }
	}
	return filtered
}

func matchesPrefix(category, prefix []string) bool {
	if len(category) < len(prefix) { return false }
	for i, p := range prefix {
		if !strings.EqualFold(category[i], p) { return false }
	}
	return true
}
