package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/mojek/aw-cli/config"
	"github.com/mojek/aw-cli/internal/api"
	"github.com/mojek/aw-cli/internal/output"
	"github.com/mojek/aw-cli/internal/report"
)

func loadConfigAndClient() (config.Config, *api.Client) {
	cfg := config.Load(flagConfig)

	host := cfg.Server.Host
	port := cfg.Server.Port
	if flagHost != "" {
		host = flagHost
	}
	if flagPort != 0 {
		port = flagPort
	}

	client := api.NewFromHostPort(host, port)
	return cfg, client
}

func resolveHostname(client *api.Client, cfg config.Config) (string, error) {
	if cfg.Defaults.Hostname != "" {
		return cfg.Defaults.Hostname, nil
	}
	info, err := client.GetInfo()
	if err != nil {
		return "", fmt.Errorf("cannot detect hostname (is ActivityWatch running?): %w", err)
	}
	return info.Hostname, nil
}

func resolveLimit(cfg config.Config) int {
	if flagLimit > 0 {
		return flagLimit
	}
	return cfg.Defaults.Limit
}

func runReport(tr api.TimeRange, categoryFilter string) error {
	cfg, client := loadConfigAndClient()

	hostname, err := resolveHostname(client, cfg)
	if err != nil {
		return err
	}

	cats, _ := client.GetCategories()

	var query string
	if categoryFilter != "" {
		query = report.BuildQueryFiltered(hostname, cats, categoryFilter)
	} else {
		query = report.BuildQuery(hostname, cats)
	}

	resultMap, err := client.QueryMap(tr, query)
	if err != nil {
		return fmt.Errorf("query failed: %w", err)
	}

	rpt := report.BuildFromQueryMap(resultMap, tr, resolveLimit(cfg))

	format := resolveFormat(cfg.Defaults.Format)
	switch format {
	case "json":
		return output.JSON(os.Stdout, rpt)
	case "csv":
		return output.CSV(os.Stdout, rpt)
	default:
		return output.Table(os.Stdout, rpt, noColor)
	}
}

func todayRange() api.TimeRange {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	stop := start.Add(24 * time.Hour)
	return api.TimeRange{Start: start, Stop: stop}
}
