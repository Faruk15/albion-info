package bot

import (
	"context"
	"log/slog"

	"albion-info/internal/market"

	"github.com/bwmarrin/discordgo"
)

type DiscordMessenger struct {
	Session *discordgo.Session
}

func (m DiscordMessenger) Send(channelID string, response market.Response) error {
	if response.ImageURL != "" {
		_, err := m.Session.ChannelMessageSendComplex(channelID, buildEmbedMessage(response))
		if err == nil {
			slog.Info("discord_embed_sent", "flow", "discord_send", "channel_id", channelID, "length", len(response.Content), "image_url", response.ImageURL)
			return nil
		}
		slog.Error("discord_embed_send_failed", "flow", "discord_send", "channel_id", channelID, "image_url", response.ImageURL, "error", err)
	}

	_, err := m.Session.ChannelMessageSend(channelID, response.Content)
	if err == nil {
		slog.Info("discord_message_sent", "flow", "discord_send", "channel_id", channelID, "length", len(response.Content))
	}
	return err
}

func buildEmbedMessage(response market.Response) *discordgo.MessageSend {
	return &discordgo.MessageSend{
		Embeds: []*discordgo.MessageEmbed{{
			Description: response.Content,
			Image:       &discordgo.MessageEmbedImage{URL: response.ImageURL},
		}},
	}
}

func RegisterMessageHandler(session *discordgo.Session, handler *Handler) {
	slog.Info("discord_handler_registered", "flow", "startup")
	session.AddHandler(func(s *discordgo.Session, m *discordgo.MessageCreate) {
		if m.Author == nil {
			slog.Debug("discord_message_ignored", "flow", "discord_message", "reason", "missing_author")
			return
		}
		_ = handler.HandleMessage(context.Background(), m.Author.Bot, m.ChannelID, m.Content)
	})
}
