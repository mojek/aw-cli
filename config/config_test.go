package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg := Load("")
	if cfg.Server.Host != "localhost" { t.Errorf("Host = %s, want localhost", cfg.Server.Host) }
	if cfg.Server.Port != 5600 { t.Errorf("Port = %d, want 5600", cfg.Server.Port) }
	if cfg.Defaults.Limit != 10 { t.Errorf("Limit = %d, want 10", cfg.Defaults.Limit) }
}

func TestLoadFromFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	os.WriteFile(path, []byte("server:\n  host: 192.168.1.100\n  port: 5601\ndefaults:\n  format: json\n  limit: 20\n  hostname: my-pc\ncategories:\n  highlight:\n    - Work > Programming\n"), 0644)
	cfg := Load(path)
	if cfg.Server.Host != "192.168.1.100" { t.Errorf("Host = %s", cfg.Server.Host) }
	if cfg.Server.Port != 5601 { t.Errorf("Port = %d", cfg.Server.Port) }
	if cfg.Defaults.Format != "json" { t.Errorf("Format = %s", cfg.Defaults.Format) }
	if cfg.Defaults.Limit != 20 { t.Errorf("Limit = %d", cfg.Defaults.Limit) }
	if cfg.Defaults.Hostname != "my-pc" { t.Errorf("Hostname = %s", cfg.Defaults.Hostname) }
	if len(cfg.Categories.Highlight) != 1 { t.Errorf("Highlight = %v", cfg.Categories.Highlight) }
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	cfg := Load("/nonexistent/config.yaml")
	if cfg.Server.Host != "localhost" { t.Errorf("Host = %s, want localhost", cfg.Server.Host) }
}
