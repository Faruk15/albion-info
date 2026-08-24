package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadRequiresDiscordToken(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "")
	t.Setenv("DISCORD_APPLICATION_ID", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected missing token error")
	}
}

func TestLoadReadsAuthenticationEnvironment(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "secret-token")
	t.Setenv("DISCORD_APPLICATION_ID", "app-id")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.DiscordToken != "secret-token" {
		t.Fatalf("DiscordToken = %q, want %q", cfg.DiscordToken, "secret-token")
	}
	if cfg.DiscordApplicationID != "app-id" {
		t.Fatalf("DiscordApplicationID = %q, want %q", cfg.DiscordApplicationID, "app-id")
	}
}

func TestDefaultsAreBuiltInNotEnvironmentDriven(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "secret-token")
	t.Setenv("COMMAND_PREFIX", "/ignored")
	t.Setenv("HTTP_TIMEOUT_SECONDS", "99")
	t.Setenv("CACHE_TTL_CURRENT_SECONDS", "99")
	t.Setenv("CACHE_TTL_HISTORY_SECONDS", "99")
	t.Setenv("ITEMS_CACHE_PATH", "/ignored/items.json")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.CommandPrefix != "!market" {
		t.Fatalf("CommandPrefix = %q, want !market", cfg.CommandPrefix)
	}
	if cfg.HTTPTimeout != 10*time.Second {
		t.Fatalf("HTTPTimeout = %s, want 10s", cfg.HTTPTimeout)
	}
	if cfg.CurrentCacheTTL != 120*time.Second {
		t.Fatalf("CurrentCacheTTL = %s, want 120s", cfg.CurrentCacheTTL)
	}
	if cfg.HistoryCacheTTL != 3600*time.Second {
		t.Fatalf("HistoryCacheTTL = %s, want 3600s", cfg.HistoryCacheTTL)
	}
	if cfg.AlbionAPIBaseURL != "https://west.albion-online-data.com/api/v2" {
		t.Fatalf("AlbionAPIBaseURL = %q", cfg.AlbionAPIBaseURL)
	}
	if cfg.ItemsCachePath != "data/items.json" {
		t.Fatalf("ItemsCachePath = %q, want data/items.json", cfg.ItemsCachePath)
	}
	if cfg.ItemsMetadataURL == "" {
		t.Fatal("ItemsMetadataURL must be built in")
	}
}

func TestLoadReadsDotEnvWhenEnvironmentIsUnset(t *testing.T) {
	dir := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldwd); err != nil {
			t.Fatalf("Chdir() cleanup error = %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("DISCORD_TOKEN=from-dotenv\nDISCORD_APPLICATION_ID=app-from-dotenv\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("DISCORD_TOKEN", "")
	t.Setenv("DISCORD_APPLICATION_ID", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.DiscordToken != "from-dotenv" {
		t.Fatalf("DiscordToken = %q, want from-dotenv", cfg.DiscordToken)
	}
	if cfg.DiscordApplicationID != "app-from-dotenv" {
		t.Fatalf("DiscordApplicationID = %q, want app-from-dotenv", cfg.DiscordApplicationID)
	}
}

func TestEnvironmentOverridesDotEnv(t *testing.T) {
	dir := t.TempDir()
	oldwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() error = %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(oldwd); err != nil {
			t.Fatalf("Chdir() cleanup error = %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("DISCORD_TOKEN=from-dotenv\n"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Setenv("DISCORD_TOKEN", "from-env")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.DiscordToken != "from-env" {
		t.Fatalf("DiscordToken = %q, want from-env", cfg.DiscordToken)
	}
}

func TestMetadataTimeoutIsLongerThanAPIHTTPTimeout(t *testing.T) {
	t.Setenv("DISCORD_TOKEN", "secret-token")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.MetadataHTTPTimeout <= cfg.HTTPTimeout {
		t.Fatalf("MetadataHTTPTimeout = %s, want greater than HTTPTimeout %s", cfg.MetadataHTTPTimeout, cfg.HTTPTimeout)
	}
}
