package resolver

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

type HTTPMetadataSource struct {
	URL    string
	Client *http.Client
}

func NewHTTPMetadataSource(url string, timeout time.Duration) HTTPMetadataSource {
	return HTTPMetadataSource{
		URL: url,
		Client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (s HTTPMetadataSource) Fetch(ctx context.Context) ([]byte, error) {
	slog.Info("metadata_fetch_started", "flow", "item_resolver", "url", s.URL)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		slog.Error("metadata_request_create_failed", "flow", "item_resolver", "url", s.URL, "error", err)
		return nil, err
	}
	req.Header.Set("User-Agent", "albion-market-discord-bot/1.0")
	req.Header.Set("Accept", "application/json")

	client := s.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("metadata_fetch_failed", "flow", "item_resolver", "url", s.URL, "error", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Error("metadata_fetch_bad_status", "flow", "item_resolver", "url", s.URL, "status", resp.StatusCode)
		return nil, fmt.Errorf("metadata status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("metadata_read_failed", "flow", "item_resolver", "url", s.URL, "error", err)
		return nil, err
	}
	slog.Info("metadata_fetch_completed", "flow", "item_resolver", "url", s.URL, "bytes", len(data))
	return data, nil
}
