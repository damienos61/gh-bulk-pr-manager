package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

const (
	appName = "gh-bulk-pr"
)

// Load charge la configuration depuis le fichier YAML, les variables d'env et les flags
func Load() (*types.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(home, ".config", appName)
	
	// Configuration de Viper
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	viper.AddConfigPath(".")
	viper.AutomaticEnv()
	viper.SetEnvPrefix("GH_BULK") // Supporte GH_BULK_TOKEN, etc.

	// Définition des valeurs par défaut
	setDefaults()

	// Tentative de lecture du fichier
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Créer le dossier et le fichier par défaut si absent
			return createDefaultConfig(filepath.Join(configDir, "config.yaml"))
		}
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	var config types.Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	// Priorité absolue au GITHUB_TOKEN de l'environnement s'il existe
	if envToken := os.Getenv("GITHUB_TOKEN"); envToken != "" {
		config.GitHubToken = envToken
	} else if envToken := os.Getenv("GH_TOKEN"); envToken != "" {
		config.GitHubToken = envToken
	}

	return &config, nil
}

func setDefaults() {
	viper.SetDefault("max_workers", 5)
	viper.SetDefault("dry_run_by_default", false)
	viper.SetDefault("default_labels", map[string]string{
		"automated": "🤖",
		"bug":       "🐛",
		"feature":   "✨",
		"hotfix":    "🚑",
	})
}

// createDefaultConfig initialise un fichier de configuration vierge
func createDefaultConfig(path string) (*types.Config, error) {
	config := &types.Config{
		MaxWorkers:      5,
		DryRunByDefault: false,
		DefaultLabels: map[string]string{
			"automated": "🤖",
			"bug":       "🐛",
			"feature":   "✨",
			"hotfix":    "🚑",
		},
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := Save(config); err != nil {
		return nil, err
	}

	return config, nil
}

// Save persiste la configuration actuelle sur le disque
func Save(config *types.Config) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	configDir := filepath.Join(home, ".config", appName)
	configFile := filepath.Join(configDir, "config.yaml")

	// On ne sauvegarde pas le token s'il est sensible (optionnel, selon tes besoins)
	viper.Set("default_repo", config.DefaultRepo)
	viper.Set("github_token", config.GitHubToken)
	viper.Set("default_labels", config.DefaultLabels)
	viper.Set("max_workers", config.MaxWorkers)
	viper.Set("dry_run_by_default", config.DryRunByDefault)

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	if err := viper.WriteConfigAs(configFile); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// Helpers pour accès rapide
func GetDefaultRepo() (string, error) {
	c, err := Load()
	if err != nil {
		return "", err
	}
	return c.DefaultRepo, nil
}

func GetGitHubToken() (string, error) {
	c, err := Load()
	if err != nil {
		return "", err
	}
	return c.GitHubToken, nil
}