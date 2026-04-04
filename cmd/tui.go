package cmd

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/mojek/aw-cli/internal/tui"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Launch interactive TUI dashboard",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, client := loadConfigAndClient()
		hostname, err := resolveHostname(client, cfg)
		if err != nil {
			return err
		}
		cats, _ := client.GetCategories()
		limit := resolveLimit(cfg)

		model := tui.NewModel(client, hostname, cats, limit)
		p := tea.NewProgram(model, tea.WithAltScreen())
		_, err = p.Run()
		return err
	},
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}
