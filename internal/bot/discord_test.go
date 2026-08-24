package bot

import (
	"testing"

	"albion-info/internal/market"
)

func TestBuildEmbedMessageUsesFullWidthImage(t *testing.T) {
	imageURL := "https://render.albiononline.com/v1/item/T6_HIDE.png"

	msg := buildEmbedMessage(market.Response{
		Content:  "```text\nwide table\n```",
		ImageURL: imageURL,
	})

	if len(msg.Embeds) != 1 {
		t.Fatalf("embeds = %d, want 1", len(msg.Embeds))
	}
	embed := msg.Embeds[0]
	if embed.Description != "```text\nwide table\n```" {
		t.Fatalf("Description = %q", embed.Description)
	}
	if embed.Image == nil || embed.Image.URL != imageURL {
		t.Fatalf("Image = %#v, want URL %q", embed.Image, imageURL)
	}
	if embed.Thumbnail != nil {
		t.Fatalf("Thumbnail = %#v, want nil so table keeps full width", embed.Thumbnail)
	}
}
