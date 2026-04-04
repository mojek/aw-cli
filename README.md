# aw-cli

A fast, terminal-native CLI for [ActivityWatch](https://activitywatch.net/). Query your activity data, generate reports, and explore your time tracking in an interactive TUI dashboard.

## Features

- **Fast reports** — `aw today`, `aw yesterday`, `aw week` for quick overviews
- **Flexible queries** — `aw stat` with date, hour, and duration filters
- **Interactive TUI** — `aw tui` for a full dashboard with day navigation, hourly heatmaps, and weekly views
- **Multiple output formats** — Table (colored), JSON (pipe-friendly), CSV
- **Auto-detection** — TTY gets colored tables, pipes get JSON. AI agents work with zero flags
- **Zero dependencies** — Single binary, no Python required

## Install

### From source

```bash
go install github.com/mojek/aw-cli@latest
```

### From releases

Download the latest binary from [Releases](https://github.com/mojek/aw-cli/releases).

## Usage

```bash
# Quick reports
aw today
aw yesterday
aw week

# Flexible queries
aw stat 2026-04-01              # specific day
aw stat 2026-04-01 --hour 9     # 09:00-10:00
aw stat 2026-04-01 --from 9 --to 12  # range
aw stat --last 3d               # last 3 days
aw stat --last 2h               # last 2 hours

# Filter by category
aw today --category "Work > Programming"

# Output formats
aw today --format json
aw today --format csv

# Interactive dashboard
aw tui

# Inspect
aw buckets
aw categories
```

## Configuration

Optional config file at `~/.config/aw-cli/config.yaml`:

```yaml
server:
  host: localhost
  port: 5600

defaults:
  format: table
  limit: 10
  hostname: my-pc

categories:
  highlight:
    - Work > Programming
```

## Requirements

- [ActivityWatch](https://activitywatch.net/) running on `localhost:5600`

## License

MIT
