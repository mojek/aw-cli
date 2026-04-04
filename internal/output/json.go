package output

import (
	"encoding/json"
	"io"

	"github.com/mojek/aw-cli/internal/report"
)

type jsonEntry struct {
	Key           string  `json:"key"`
	DurationSec   float64 `json:"duration_seconds"`
	DurationHuman string  `json:"duration"`
}

type jsonReport struct {
	Period       jsonPeriod  `json:"period"`
	Categories   []jsonEntry `json:"categories"`
	Titles       []jsonEntry `json:"titles"`
	Apps         []jsonEntry `json:"apps"`
	TotalSeconds float64     `json:"total_seconds"`
	TotalHuman   string      `json:"total"`
}

type jsonPeriod struct {
	Start string `json:"start"`
	Stop  string `json:"stop"`
}

// JSON writes the report as JSON to the writer.
func JSON(w io.Writer, rpt report.Report) error {
	jr := jsonReport{
		Period: jsonPeriod{
			Start: rpt.Period.Start.Format("2006-01-02T15:04:05"),
			Stop:  rpt.Period.Stop.Format("2006-01-02T15:04:05"),
		},
		Categories:   entriesToJSON(rpt.Categories),
		Titles:       entriesToJSON(rpt.Titles),
		Apps:         entriesToJSON(rpt.Apps),
		TotalSeconds: rpt.Total.Seconds(),
		TotalHuman:   FormatDuration(rpt.Total),
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(jr)
}

func entriesToJSON(entries []report.ReportEntry) []jsonEntry {
	result := make([]jsonEntry, len(entries))
	for i, e := range entries {
		result[i] = jsonEntry{
			Key:           e.Key,
			DurationSec:   e.Duration.Seconds(),
			DurationHuman: FormatDuration(e.Duration),
		}
	}
	return result
}
