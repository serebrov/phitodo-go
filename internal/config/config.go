package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config represents the application configuration
type Config struct {
	GitHub GitHubConfig `toml:"github"`
	Toggl  TogglConfig  `toml:"toggl"`
	UI     UIConfig     `toml:"ui"`
}

// GitHubConfig contains GitHub-related settings
type GitHubConfig struct {
	Token        string   `toml:"token"`
	AllowedRepos []string `toml:"allowed_repos"`
}

// TogglConfig contains Toggl-related settings
type TogglConfig struct {
	Token              string   `toml:"token"`
	HiddenProjectNames []string `toml:"hidden_project_names"`
}

// UIConfig contains UI-related settings
type UIConfig struct {
	ShowCompletedCount int  `toml:"show_completed_count"` // How many completed tasks to show
	VimMode            bool `toml:"vim_mode"`             // Enable vim-style keybindings
}

// DefaultConfig returns a config with default values
func DefaultConfig() *Config {
	return &Config{
		UI: UIConfig{
			ShowCompletedCount: 50,
			VimMode:            true,
		},
	}
}

// GetDataDir returns the data directory path
func GetDataDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(homeDir, ".phitodo"), nil
}

// LoadConfig loads configuration from file or returns defaults
func LoadConfig() (*Config, error) {
	dataDir, err := GetDataDir()
	if err != nil {
		return DefaultConfig(), nil
	}

	configPath := filepath.Join(dataDir, "config.toml")

	// Check if config file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return DefaultConfig(), nil
	}

	var config Config
	if _, err := toml.DecodeFile(configPath, &config); err != nil {
		return DefaultConfig(), nil
	}

	return &config, nil
}

// SaveConfig saves the configuration to file
func SaveConfig(config *Config) error {
	dataDir, err := GetDataDir()
	if err != nil {
		return err
	}

	// Ensure directory exists
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return err
	}

	configPath := filepath.Join(dataDir, "config.toml")
	f, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	return encoder.Encode(config)
}
