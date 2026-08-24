package bot

import (
	"context"
	"errors"
	"testing"

	"albion-info/internal/market"
)

type fakeMarketService struct {
	responses []market.Response
	err       error
	calls     int
}

func (f *fakeMarketService) Handle(ctx context.Context, message string) ([]market.Response, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return f.responses, nil
}

type fakeMessenger struct {
	sent []sentMessage
}

type sentMessage struct {
	channelID string
	response  market.Response
}

func (f *fakeMessenger) Send(channelID string, response market.Response) error {
	f.sent = append(f.sent, sentMessage{channelID: channelID, response: response})
	return nil
}

func TestHandlerIgnoresBotMessages(t *testing.T) {
	service := &fakeMarketService{}
	messenger := &fakeMessenger{}
	h := NewHandler(service, messenger)

	if err := h.HandleMessage(context.Background(), true, "c1", "!market help"); err != nil {
		t.Fatalf("HandleMessage() returned error: %v", err)
	}
	if service.calls != 0 || len(messenger.sent) != 0 {
		t.Fatalf("service calls = %d, sent = %#v", service.calls, messenger.sent)
	}
}

func TestHandlerIgnoresNonMarketMessages(t *testing.T) {
	service := &fakeMarketService{}
	messenger := &fakeMessenger{}
	h := NewHandler(service, messenger)

	if err := h.HandleMessage(context.Background(), false, "c1", "hello"); err != nil {
		t.Fatalf("HandleMessage() returned error: %v", err)
	}
	if service.calls != 0 || len(messenger.sent) != 0 {
		t.Fatalf("service calls = %d, sent = %#v", service.calls, messenger.sent)
	}
}

func TestHandlerSendsServiceResponses(t *testing.T) {
	service := &fakeMarketService{responses: []market.Response{{Content: "one"}, {Content: "two"}}}
	messenger := &fakeMessenger{}
	h := NewHandler(service, messenger)

	if err := h.HandleMessage(context.Background(), false, "c1", "!market help"); err != nil {
		t.Fatalf("HandleMessage() returned error: %v", err)
	}
	if len(messenger.sent) != 2 {
		t.Fatalf("sent = %#v, want 2 messages", messenger.sent)
	}
}

func TestHandlerSendsImageResponseToMessenger(t *testing.T) {
	imageURL := "https://render.albiononline.com/v1/item/T4_SHOES_LEATHER_SET2.png"
	service := &fakeMarketService{responses: []market.Response{{Content: "price table", ImageURL: imageURL}}}
	messenger := &fakeMessenger{}
	h := NewHandler(service, messenger)

	if err := h.HandleMessage(context.Background(), false, "c1", "!market botas de assassino"); err != nil {
		t.Fatalf("HandleMessage() returned error: %v", err)
	}
	if len(messenger.sent) != 1 {
		t.Fatalf("sent = %#v, want 1 message", messenger.sent)
	}
	if messenger.sent[0].response.ImageURL != imageURL {
		t.Fatalf("ImageURL = %q", messenger.sent[0].response.ImageURL)
	}
}

func TestHandlerSendsFriendlyError(t *testing.T) {
	service := &fakeMarketService{err: errors.New("boom")}
	messenger := &fakeMessenger{}
	h := NewHandler(service, messenger)

	if err := h.HandleMessage(context.Background(), false, "c1", "!market help"); err != nil {
		t.Fatalf("HandleMessage() returned error: %v", err)
	}
	if len(messenger.sent) != 1 || messenger.sent[0].channelID != "c1" || messenger.sent[0].response.Content != "Erro interno ao processar o comando." {
		t.Fatalf("sent = %#v", messenger.sent)
	}
}
