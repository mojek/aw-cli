package config

import (
	"fmt"
	"os"
	"path/filepath"
	"gopkg.in/yaml.v3"
)

type ServerConfig struct { Host string `yaml:"host"`; Port int `yaml:"port"` }
type DefaultsConfig struct { Format string `yaml:"format"`; Limit int `yaml:"limit"`; Hostname string `yaml:"hostname"` }
type CategoriesConfig struct { Highlight []string `yaml:"highlight"` }
type Config struct { Server ServerConfig `yaml:"server"`; Defaults DefaultsConfig `yaml:"defaults"`; Categories CategoriesConfig `yaml:"categories"` }

func defaults() Config {
	return Config{Server: ServerConfig{Host: "localhost", Port: 5600}, Defaults: DefaultsConfig{Limit: 10}}
}

func Load(path string) Config {
	cfg := defaults()
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil { return cfg }
		path = filepath.Join(home, ".config", "aw-cli", "config.yaml")
	}
	data, err := os.ReadFile(path)
	if err != nil { return cfg }
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "warning: invalid config %s: %v\n", path, err)
		return defaults()
	}
	if cfg.Server.Host == "" { cfg.Server.Host = "localhost" }
	if cfg.Server.Port == 0 { cfg.Server.Port = 5600 }
	if cfg.Defaults.Limit == 0 { cfg.Defaults.Limit = 10 }
	return cfg
}
