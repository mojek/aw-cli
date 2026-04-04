package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	flagHost   string
	flagPort   int
	flagFormat string
	flagLimit  int
	flagConfig string
	noColor    bool
)

var rootCmd = &cobra.Command{
	Use:   "aw",
	Short: "ActivityWatch CLI — query your time tracking data",
	Long:  "A command-line interface for ActivityWatch. Query activity data, generate reports, and explore your time tracking in an interactive TUI.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagHost, "host", "", "ActivityWatch server host (default: from config or localhost)")
	rootCmd.PersistentFlags().IntVar(&flagPort, "port", 0, "ActivityWatch server port (default: from config or 5600)")
	rootCmd.PersistentFlags().StringVarP(&flagFormat, "format", "f", "", "Output format: table, json, csv (default: auto-detect)")
	rootCmd.PersistentFlags().IntVarP(&flagLimit, "limit", "l", 0, "Top N entries in report (default: from config or 10)")
	rootCmd.PersistentFlags().StringVar(&flagConfig, "config", "", "Path to config file")
	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable colored output")
}

// resolveFormat returns the effective output format.
// Priority: --format flag > config default > auto-detect (table if TTY, json if pipe).
func resolveFormat(cfgDefault string) string {
	if flagFormat != "" {
		return flagFormat
	}
	if cfgDefault != "" {
		return cfgDefault
	}
	if term.IsTerminal(int(os.Stdout.Fd())) {
		return "table"
	}
	return "json"
}
