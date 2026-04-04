package report

import (
	"testing"
	"time"
)

func TestFilterByCategory(t *testing.T) {
	rpt := Report{
		Categories: []ReportEntry{
			{Key: "Work > Programming", Duration: 60 * time.Minute, Category: []string{"Work", "Programming"}},
			{Key: "Media > Social", Duration: 30 * time.Minute, Category: []string{"Media", "Social"}},
			{Key: "Work > Email", Duration: 10 * time.Minute, Category: []string{"Work", "Email"}},
		},
	}
	filtered := FilterCategories(rpt, "Work")
	if len(filtered.Categories) != 2 { t.Fatalf("got %d categories, want 2", len(filtered.Categories)) }
	if filtered.Categories[0].Key != "Work > Programming" { t.Errorf("first = %s", filtered.Categories[0].Key) }
}

func TestFilterByCategoryExact(t *testing.T) {
	rpt := Report{
		Categories: []ReportEntry{
			{Key: "Work > Programming", Duration: 60 * time.Minute, Category: []string{"Work", "Programming"}},
			{Key: "Work > Programming > Go", Duration: 20 * time.Minute, Category: []string{"Work", "Programming", "Go"}},
		},
	}
	filtered := FilterCategories(rpt, "Work > Programming")
	if len(filtered.Categories) != 2 { t.Fatalf("got %d categories, want 2 (prefix match)", len(filtered.Categories)) }
}
