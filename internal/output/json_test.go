package output

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/mojek/aw-cli/internal/api"
	"github.com/mojek/aw-cli/internal/report"
)

func sampleReport() report.Report {
	return report.Report{
		Period: api.TimeRange{
			Start: time.Date(2026, 4, 4, 0, 0, 0, 0, time.UTC),
			Stop:  time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC),
		},
		Categories: []report.ReportEntry{
			{Key: "Work > Programming", Duration: 90 * time.Minute},
			{Key: "Media > Social", Duration: 30 * time.Minute},
		},
		Titles: []report.ReportEntry{
			{Key: "VS Code", Duration: 60 * time.Minute},
		},
		Apps: []report.ReportEntry{
			{Key: "code", Duration: 70 * time.Minute},
		},
		Total: 120 * time.Minute,
	}
}

func TestJSON(t *testing.T) {
	var buf bytes.Buffer
	rpt := sampleReport()

	if err := JSON(&buf, rpt); err != nil {
		t.Fatalf("JSON: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("parse output: %v", err)
	}

	if _, ok := parsed["categories"]; !ok {
		t.Error("missing categories key")
	}
	if _, ok := parsed["total_seconds"]; !ok {
		t.Error("missing total_seconds key")
	}
}
