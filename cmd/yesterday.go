package cmd

import (
	"time"

	"github.com/mojek/aw-cli/internal/api"
	"github.com/spf13/cobra"
)

var yesterdayCmd = &cobra.Command{
	Use:   "yesterday",
	Short: "Show yesterday's activity report",
	RunE: func(cmd *cobra.Command, args []string) error {
		now := time.Now()
		start := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())
		stop := start.Add(24 * time.Hour)
		cat, _ := cmd.Flags().GetString("category")
		return runReport(api.TimeRange{Start: start, Stop: stop}, cat)
	},
}

func init() {
	yesterdayCmd.Flags().String("category", "", "Filter by category")
	rootCmd.AddCommand(yesterdayCmd)
}
