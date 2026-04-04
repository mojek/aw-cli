package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var categoriesCmd = &cobra.Command{
	Use:   "categories",
	Short: "List categories configured in ActivityWatch",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, client := loadConfigAndClient()
		cats, err := client.GetCategories()
		if err != nil {
			return err
		}

		format := resolveFormat(cfg.Defaults.Format)
		if format == "json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(cats)
		}

		// Table output
		header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
		if noColor {
			fmt.Fprintf(os.Stdout, "\n  Categories\n\n")
		} else {
			fmt.Fprintf(os.Stdout, "\n%s\n\n", header.Render("  Categories"))
		}
		for _, c := range cats {
			name := strings.Join(c.Name, " > ")
			fmt.Fprintf(os.Stdout, "  %-40s  regex=%s\n", name, c.Rule.Regex)
		}
		fmt.Fprintln(os.Stdout)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(categoriesCmd)
}
