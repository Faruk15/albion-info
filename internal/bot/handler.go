package bot

import (
	"context"
	"log/slog"
	"strings"

	"albion-info/internal/market"
)

type MarketService interface {
	Handle(ctx context.Context, message string) ([]market.Response, error)
}

type Messenger interface {
	Send(channelID string, response market.Response) error
}

type Handler struct {
	service   MarketService
	messenger Messenger
}

func NewHandler(service MarketService, messenger Messenger) *Handler {
	return &Handler{service: service, messenger: messenger}
}

func (h *Handler) HandleMessage(ctx context.Context, authorBot bool, channelID string, content string) error {
	if authorBot || !strings.HasPrefix(strings.TrimSpace(content), "!market") {
		if authorBot {
			slog.Debug("discord_message_ignored", "flow", "discord_message", "reason", "author_bot", "channel_id", channelID)
		}
		return nil
	}

	slog.Info("discord_market_message_received", "flow", "discord_message", "channel_id", channelID, "content", content)
	responses, err := h.service.Handle(ctx, content)
	if err != nil {
		slog.Error("market_service_failed", "flow", "discord_message", "channel_id", channelID, "error", err)
		return h.messenger.Send(channelID, market.Response{Content: "Erro interno ao processar o comando."})
	}

	slog.Info("discord_market_responses_ready", "flow", "discord_message", "channel_id", channelID, "messages", len(responses))
	for _, response := range responses {
		slog.Info("discord_message_sending", "flow", "discord_send", "channel_id", channelID, "length", len(response.Content), "image_set", response.ImageURL != "")
		if err := h.messenger.Send(channelID, response); err != nil {
			slog.Error("discord_message_send_failed", "flow", "discord_send", "channel_id", channelID, "error", err)
			return err
		}
	}
	slog.Info("discord_market_message_completed", "flow", "discord_message", "channel_id", channelID)
	return nil
}
