package output

import (
	"encoding/csv"
	"fmt"
	"io"

	"github.com/mojek/aw-cli/internal/report"
)

// CSV writes the report as CSV to the writer.
func CSV(w io.Writer, rpt report.Report) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	writer.Write([]string{"section", "key", "duration_seconds", "duration"})

	for _, e := range rpt.Categories {
		writer.Write([]string{"category", e.Key, fmt.Sprintf("%.1f", e.Duration.Seconds()), FormatDuration(e.Duration)})
	}
	for _, e := range rpt.Titles {
		writer.Write([]string{"title", e.Key, fmt.Sprintf("%.1f", e.Duration.Seconds()), FormatDuration(e.Duration)})
	}
	for _, e := range rpt.Apps {
		writer.Write([]string{"app", e.Key, fmt.Sprintf("%.1f", e.Duration.Seconds()), FormatDuration(e.Duration)})
	}

	return writer.Error()
}
