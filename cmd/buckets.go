package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var bucketsCmd = &cobra.Command{
	Use:   "buckets",
	Short: "List all ActivityWatch buckets",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, client := loadConfigAndClient()
		buckets, err := client.GetBuckets()
		if err != nil {
			return err
		}

		format := resolveFormat(cfg.Defaults.Format)
		if format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(buckets)
		}

		// Table output
		keys := make([]string, 0, len(buckets))
		for k := range buckets {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
		if noColor {
			fmt.Fprintf(os.Stdout, "\n  Buckets\n\n")
		} else {
			fmt.Fprintf(os.Stdout, "\n%s\n\n", header.Render("  Buckets"))
		}
		for _, k := range keys {
			b := buckets[k]
			fmt.Fprintf(os.Stdout, "  %-40s  type=%-20s  host=%s\n", b.ID, b.Type, b.Hostname)
		}
		fmt.Fprintln(os.Stdout)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(bucketsCmd)
}
