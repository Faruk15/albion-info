package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"albion-info/internal/albionapi"
	"albion-info/internal/bot"
	"albion-info/internal/config"
	"albion-info/internal/logging"
	"albion-info/internal/market"
	"albion-info/internal/resolver"

	"github.com/bwmarrin/discordgo"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	logging.ConfigureDefault()
	slog.Info("application_starting", "flow", "startup")

	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration_failed", "flow", "startup", "error", err)
		return err
	}
	slog.Info("configuration_loaded",
		"flow", "startup",
		"base_url", cfg.AlbionAPIBaseURL,
		"command_prefix", cfg.CommandPrefix,
		"items_cache_path", cfg.ItemsCachePath,
		"http_timeout", cfg.HTTPTimeout.String(),
		"metadata_timeout", cfg.MetadataHTTPTimeout.String(),
	)

	cities := resolver.NewCityResolver()
	items := resolver.NewItemResolver(cfg.ItemsCachePath, resolver.NewHTTPMetadataSource(cfg.ItemsMetadataURL, cfg.MetadataHTTPTimeout))
	slog.Info("item_metadata_loading", "flow", "startup", "cache_path", cfg.ItemsCachePath)
	if err := items.Load(context.Background()); err != nil {
		slog.Error("item_metadata_load_failed", "flow", "startup", "error", err)
		return fmt.Errorf("load item metadata: %w", err)
	}
	slog.Info("item_metadata_loaded", "flow", "startup")

	api := albionapi.NewClient(cfg.AlbionAPIBaseURL, cfg.HTTPTimeout)
	service := market.NewService(items, cities, api, market.NewFormatter(), time.Time{})

	session, err := discordgo.New("Bot " + cfg.DiscordToken)
	if err != nil {
		slog.Error("discord_session_create_failed", "flow", "startup", "error", err)
		return err
	}
	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent

	messenger := bot.DiscordMessenger{Session: session}
	handler := bot.NewHandler(service, messenger)
	bot.RegisterMessageHandler(session, handler)

	slog.Info("discord_connecting", "flow", "startup")
	if err := session.Open(); err != nil {
		slog.Error("discord_connect_failed", "flow", "startup", "error", err)
		return err
	}
	defer session.Close()

	slog.Info("application_running", "flow", "startup")
	fmt.Println("Albion market bot is running.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	sig := <-stop
	slog.Info("application_stopping", "flow", "shutdown", "signal", sig.String())
	return nil
}
