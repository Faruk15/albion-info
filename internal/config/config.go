package config

import (
	"bufio"
	"errors"
	"log/slog"
	"os"
	"strings"
	"time"
)

const (
	CommandPrefixDefault    = "!market"
	AlbionAPIBaseURLDefault = "https://west.albion-online-data.com/api/v2"
	ItemsMetadataURLDefault = "https://raw.githubusercontent.com/ao-data/ao-bin-dumps/master/formatted/items.json"
	ItemsCachePathDefault   = "data/items.json"

	HTTPTimeoutDefault     = 10 * time.Second
	MetadataTimeoutDefault = 60 * time.Second
	CurrentCacheTTLDefault = 120 * time.Second
	HistoryCacheTTLDefault = 3600 * time.Second
)

var ErrMissingDiscordToken = errors.New("DISCORD_TOKEN is required")

type Config struct {
	DiscordToken         string
	DiscordApplicationID string
	AlbionAPIBaseURL     string
	CommandPrefix        string
	HTTPTimeout          time.Duration
	MetadataHTTPTimeout  time.Duration
	CurrentCacheTTL      time.Duration
	HistoryCacheTTL      time.Duration
	ItemsMetadataURL     string
	ItemsCachePath       string
}

func Load() (Config, error) {
	dotenv := readDotEnv(".env")
	token := configValue("DISCORD_TOKEN", dotenv)
	if token == "" {
		slog.Error("config_missing_discord_token", "flow", "config", "dotenv_loaded", len(dotenv) > 0)
		return Config{}, ErrMissingDiscordToken
	}

	cfg := Config{
		DiscordToken:         token,
		DiscordApplicationID: configValue("DISCORD_APPLICATION_ID", dotenv),
		AlbionAPIBaseURL:     AlbionAPIBaseURLDefault,
		CommandPrefix:        CommandPrefixDefault,
		HTTPTimeout:          HTTPTimeoutDefault,
		MetadataHTTPTimeout:  MetadataTimeoutDefault,
		CurrentCacheTTL:      CurrentCacheTTLDefault,
		HistoryCacheTTL:      HistoryCacheTTLDefault,
		ItemsMetadataURL:     ItemsMetadataURLDefault,
		ItemsCachePath:       ItemsCachePathDefault,
	}
	slog.Info("config_loaded",
		"flow", "config",
		"dotenv_loaded", len(dotenv) > 0,
		"application_id_set", cfg.DiscordApplicationID != "",
		"base_url", cfg.AlbionAPIBaseURL,
		"items_cache_path", cfg.ItemsCachePath,
	)
	return cfg, nil
}

func configValue(key string, dotenv map[string]string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return strings.TrimSpace(dotenv[key])
}

func readDotEnv(path string) map[string]string {
	values := map[string]string{}
	file, err := os.Open(path)
	if err != nil {
		slog.Info("dotenv_not_loaded", "flow", "config", "path", path, "error", err)
		return values
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key != "" {
			values[key] = value
		}
	}
	slog.Info("dotenv_loaded", "flow", "config", "path", path, "keys", len(values))
	return values
}
