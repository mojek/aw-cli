package output

import (
	"fmt"
	"io"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/mojek/aw-cli/internal/report"
)

var (
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	durationStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	barWidth      = 20
)

// Table writes the report as a formatted table to the writer.
func Table(w io.Writer, rpt report.Report, noColor bool) error {
	// Header
	headerText := fmt.Sprintf(
		"  %s to %s · Total: %s",
		rpt.Period.Start.Format("2006-01-02"),
		rpt.Period.Stop.Format("2006-01-02"),
		FormatDuration(rpt.Total),
	)
	if noColor {
		fmt.Fprintf(w, "\n%s\n", headerText)
	} else {
		fmt.Fprintf(w, "\n%s\n", headerStyle.Render(headerText))
	}

	// Categories
	if len(rpt.Categories) > 0 {
		sectionHeader(w, "Categories", noColor)
		printEntries(w, rpt.Categories, rpt.Total, noColor)
	}

	// Top Titles
	if len(rpt.Titles) > 0 {
		sectionHeader(w, "Top Titles", noColor)
		printEntries(w, rpt.Titles, rpt.Total, noColor)
	}

	// Top Apps
	if len(rpt.Apps) > 0 {
		sectionHeader(w, "Top Apps", noColor)
		printEntries(w, rpt.Apps, rpt.Total, noColor)
	}

	fmt.Fprintln(w)
	return nil
}

func sectionHeader(w io.Writer, title string, noColor bool) {
	text := "  " + title
	if noColor {
		fmt.Fprintf(w, "\n%s\n\n", text)
	} else {
		fmt.Fprintf(w, "\n%s\n\n", headerStyle.Render(text))
	}
}

func printEntries(w io.Writer, entries []report.ReportEntry, total time.Duration, noColor bool) {
	maxKeyLen := 0
	for _, e := range entries {
		if len(e.Key) > maxKeyLen {
			maxKeyLen = len(e.Key)
		}
	}
	if maxKeyLen > 40 {
		maxKeyLen = 40
	}

	for _, e := range entries {
		fraction := float64(0)
		if total > 0 {
			fraction = float64(e.Duration) / float64(total)
		}
		bar := RenderBar(fraction, barWidth)
		key := e.Key
		if len(key) > 40 {
			key = key[:37] + "..."
		}
		durStr := FormatDuration(e.Duration)
		if noColor {
			fmt.Fprintf(w, "  %s  %-*s  %s\n", bar, maxKeyLen, key, durStr)
		} else {
			fmt.Fprintf(w, "  %s  %-*s  %s\n", bar, maxKeyLen, key, durationStyle.Render(durStr))
		}
	}
}
