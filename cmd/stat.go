package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/mojek/aw-cli/internal/api"
	"github.com/spf13/cobra"
)

var (
	statHour int
	statFrom int
	statTo   int
	statLast string
)

var statCmd = &cobra.Command{
	Use:   "stat [DATE]",
	Short: "Show activity for a specific date/time range",
	Long: `Flexible time range query. Examples:
  aw stat                       # today
  aw stat 2026-04-01            # specific day
  aw stat 2026-04-01 --hour 9   # 09:00-10:00
  aw stat 2026-04-01 --from 9 --to 12  # 09:00-12:00
  aw stat --last 3d             # last 3 days
  aw stat --last 2h             # last 2 hours`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tr, err := resolveStatTimeRange(args)
		if err != nil {
			return err
		}
		cat, _ := cmd.Flags().GetString("category")
		return runReport(tr, cat)
	},
}

func init() {
	statCmd.Flags().IntVar(&statHour, "hour", -1, "Specific hour (0-23)")
	statCmd.Flags().IntVar(&statFrom, "from", -1, "Start hour (0-23)")
	statCmd.Flags().IntVar(&statTo, "to", -1, "End hour (0-23)")
	statCmd.Flags().StringVar(&statLast, "last", "", "Relative duration (e.g. 3d, 2h, 30m)")
	statCmd.Flags().String("category", "", "Filter by category")
	rootCmd.AddCommand(statCmd)
}

func resolveStatTimeRange(args []string) (api.TimeRange, error) {
	now := time.Now()

	// --last flag takes priority
	if statLast != "" {
		dur, err := parseRelativeDuration(statLast)
		if err != nil {
			return api.TimeRange{}, err
		}
		return api.TimeRange{
			Start: now.Add(-dur),
			Stop:  now,
		}, nil
	}

	// Determine the base date
	var baseDate time.Time
	if len(args) > 0 {
		parsed, err := time.ParseInLocation("2006-01-02", args[0], now.Location())
		if err != nil {
			return api.TimeRange{}, fmt.Errorf("invalid date format (use YYYY-MM-DD): %w", err)
		}
		baseDate = parsed
	} else {
		baseDate = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	}

	// --hour flag
	if statHour >= 0 {
		start := baseDate.Add(time.Duration(statHour) * time.Hour)
		stop := start.Add(time.Hour)
		return api.TimeRange{Start: start, Stop: stop}, nil
	}

	// --from/--to flags
	if statFrom >= 0 && statTo >= 0 {
		start := baseDate.Add(time.Duration(statFrom) * time.Hour)
		stop := baseDate.Add(time.Duration(statTo) * time.Hour)
		if stop.Before(start) {
			return api.TimeRange{}, fmt.Errorf("--to (%d) must be after --from (%d)", statTo, statFrom)
		}
		return api.TimeRange{Start: start, Stop: stop}, nil
	}

	// Full day
	return api.TimeRange{
		Start: baseDate,
		Stop:  baseDate.Add(24 * time.Hour),
	}, nil
}

var relDurationRe = regexp.MustCompile(`^(\d+)([dhm])$`)

func parseRelativeDuration(s string) (time.Duration, error) {
	m := relDurationRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("invalid duration format %q (use e.g. 3d, 2h, 30m)", s)
	}

	n, _ := strconv.Atoi(m[1])
	switch m[2] {
	case "d":
		return time.Duration(n) * 24 * time.Hour, nil
	case "h":
		return time.Duration(n) * time.Hour, nil
	case "m":
		return time.Duration(n) * time.Minute, nil
	}
	return 0, fmt.Errorf("unknown unit %q", m[2])
}
