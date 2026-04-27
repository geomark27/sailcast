package userconfig

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// UserConfig se guarda en ~/.config/sailcast/config.yaml
// Nunca debe commitearse al repositorio — contiene credenciales.
type UserConfig struct {
	AWS   AWSConfig   `yaml:"aws"`
	Azure AzureConfig `yaml:"azure"`
	GCP   GCPConfig   `yaml:"gcp"`
}

type AWSConfig struct {
	AccessKeyID     string `yaml:"access_key_id"`
	SecretAccessKey string `yaml:"secret_access_key"`
	Region          string `yaml:"region"`
}

type AzureConfig struct {
	SubscriptionID string `yaml:"subscription_id"`
	TenantID       string `yaml:"tenant_id"`
	ClientID       string `yaml:"client_id"`
	ClientSecret   string `yaml:"client_secret"`
}

type GCPConfig struct {
	ProjectID       string `yaml:"project_id"`
	CredentialsFile string `yaml:"credentials_file"`
}

// ConfigPath devuelve la ruta del archivo de configuración del usuario.
func ConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "sailcast", "config.yaml"), nil
}

// Load carga la configuración del usuario. Si no existe, devuelve una vacía.
func Load() (*UserConfig, error) {
	path, err := ConfigPath()
	if err != nil {
		return &UserConfig{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &UserConfig{}, nil
		}
		return nil, fmt.Errorf("userconfig: no se pudo leer %s: %w", path, err)
	}
	var cfg UserConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("userconfig: YAML inválido: %w", err)
	}
	return &cfg, nil
}

// Save guarda la configuración con permisos 0600 (solo el usuario puede leerla).
func Save(cfg *UserConfig) error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("no se pudo crear el directorio de configuración: %w", err)
	}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func (c *AWSConfig) IsConfigured() bool {
	return c.AccessKeyID != "" && c.SecretAccessKey != ""
}

func (c *AzureConfig) IsConfigured() bool {
	return c.SubscriptionID != "" && c.TenantID != ""
}

func (c *GCPConfig) IsConfigured() bool {
	return c.ProjectID != "" || c.CredentialsFile != ""
}
