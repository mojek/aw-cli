package cmd

import "github.com/spf13/cobra"

var categoryFlag string

var todayCmd = &cobra.Command{
	Use:   "today",
	Short: "Show today's activity report",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runReport(todayRange(), categoryFlag)
	},
}

func init() {
	todayCmd.Flags().StringVar(&categoryFlag, "category", "", "Filter by category (e.g. 'Work > Programming')")
	rootCmd.AddCommand(todayCmd)
}
