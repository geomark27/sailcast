package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Providers map[string]ProviderConfig `yaml:"providers"`
	Store     StoreConfig               `yaml:"store"`
	Cache     CacheConfig               `yaml:"cache"`
	Exporters []string                  `yaml:"exporters"`
}

type ProviderConfig struct {
	Enabled bool              `yaml:"enabled"`
	Options map[string]string `yaml:"options"`
}

type StoreConfig struct {
	Driver  string            `yaml:"driver"` // "memory" | "dynamodb" | "cosmosdb" | "firestore"
	Options map[string]string `yaml:"options"`
}

type CacheConfig struct {
	Enabled  bool          `yaml:"enabled"`
	Addr     string        `yaml:"addr"`
	Password string        `yaml:"password"`
	DB       int           `yaml:"db"`
	TTL      time.Duration `yaml:"ttl"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Config: no se pudo leer %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("config: Yaml invalido: %w", err)
	}
	return &cfg, cfg.validate()
}

func (c *Config) validate() error {
	if len(c.Providers) == 0 {
		return fmt.Errorf("config: debe haber al menos un provider")
	}

	if c.Store.Driver == "" {
		c.Store.Driver = "memory"
	}

	if c.Cache.Enabled && c.Cache.Addr == "" {
		return fmt.Errorf("config: cache addr requerido cuando cache esta habilitado")
	}

	if c.Cache.TTL == 0 {
		c.Cache.TTL = 5 * time.Minute
	}

	return nil
}

func (c *Config) EnabledProviders() []string {
	var names []string
	for name, p := range c.Providers {
		if p.Enabled {
			names = append(names, name)
		}
	}
	return names
}

func (c *Config) ProviderOptions(name string) map[string]string {
	if p, ok := c.Providers[name]; ok {
		return p.Options
	}
	return map[string]string{}
}
