package albionapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"albion-info/internal/cache"
)

var ErrEmptyResponse = errors.New("albion api returned empty response")

type Client struct {
	baseURL      string
	http         *http.Client
	currentCache *cache.Memory[[]CurrentPrice]
	historyCache *cache.Memory[[]HistoryEntry]
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: timeout,
		},
		currentCache: cache.NewMemory[[]CurrentPrice](120 * time.Second),
		historyCache: cache.NewMemory[[]HistoryEntry](time.Hour),
	}
}

func (c *Client) CurrentPrices(ctx context.Context, itemID string, locations []string) ([]CurrentPrice, error) {
	cacheKey := "current:" + itemID + ":" + strings.Join(locations, ",")
	if prices, ok := c.currentCache.Get(cacheKey); ok {
		slog.Info("albion_api_cache_hit", "flow", "albion_api", "operation", "current_prices", "item_id", itemID, "locations", strings.Join(locations, ","), "records", len(prices))
		return prices, nil
	}
	slog.Info("albion_api_cache_miss", "flow", "albion_api", "operation", "current_prices", "item_id", itemID, "locations", strings.Join(locations, ","))

	endpoint := fmt.Sprintf("%s/stats/prices/%s.json?locations=%s", c.baseURL, url.PathEscape(itemID), url.QueryEscape(strings.Join(locations, ",")))
	var prices []CurrentPrice
	if err := c.getJSON(ctx, endpoint, &prices); err != nil {
		slog.Error("albion_api_current_prices_failed", "flow", "albion_api", "item_id", itemID, "locations", strings.Join(locations, ","), "error", err)
		return nil, err
	}
	if len(prices) == 0 {
		slog.Info("albion_api_current_prices_empty", "flow", "albion_api", "item_id", itemID, "locations", strings.Join(locations, ","))
		return nil, ErrEmptyResponse
	}
	c.currentCache.Set(cacheKey, prices)
	slog.Info("albion_api_current_prices_completed", "flow", "albion_api", "item_id", itemID, "locations", strings.Join(locations, ","), "records", len(prices))
	return prices, nil
}

func (c *Client) History(ctx context.Context, itemID string, location string, start, end time.Time) ([]HistoryEntry, error) {
	cacheKey := "history:" + itemID + ":" + location + ":" + start.Format("2006-01-02") + ":" + end.Format("2006-01-02")
	if history, ok := c.historyCache.Get(cacheKey); ok {
		slog.Info("albion_api_cache_hit", "flow", "albion_api", "operation", "history", "item_id", itemID, "location", location, "records", len(history))
		return history, nil
	}
	slog.Info("albion_api_cache_miss", "flow", "albion_api", "operation", "history", "item_id", itemID, "location", location, "start", start.Format("2006-01-02"), "end", end.Format("2006-01-02"))

	values := url.Values{}
	values.Set("date", start.Format("2006-01-02"))
	values.Set("end_date", end.Format("2006-01-02"))
	values.Set("locations", location)
	values.Set("time-scale", "24")

	endpoint := fmt.Sprintf("%s/stats/history/%s.json?%s", c.baseURL, url.PathEscape(itemID), values.Encode())
	var history []HistoryEntry
	if err := c.getJSON(ctx, endpoint, &history); err != nil {
		slog.Error("albion_api_history_failed", "flow", "albion_api", "item_id", itemID, "location", location, "error", err)
		return nil, err
	}
	if len(history) == 0 {
		slog.Info("albion_api_history_empty", "flow", "albion_api", "item_id", itemID, "location", location)
		return nil, ErrEmptyResponse
	}
	c.historyCache.Set(cacheKey, history)
	slog.Info("albion_api_history_completed", "flow", "albion_api", "item_id", itemID, "location", location, "records", len(history))
	return history, nil
}

func (c *Client) getJSON(ctx context.Context, endpoint string, target any) error {
	slog.Info("albion_api_request_started", "flow", "albion_api", "url", endpoint)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		slog.Error("albion_api_request_create_failed", "flow", "albion_api", "url", endpoint, "error", err)
		return err
	}
	req.Header.Set("User-Agent", "albion-market-discord-bot/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		slog.Error("albion_api_request_failed", "flow", "albion_api", "url", endpoint, "error", err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Error("albion_api_bad_status", "flow", "albion_api", "url", endpoint, "status", resp.StatusCode)
		return fmt.Errorf("albion api status %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		slog.Error("albion_api_decode_failed", "flow", "albion_api", "url", endpoint, "error", err)
		return err
	}
	slog.Info("albion_api_request_completed", "flow", "albion_api", "url", endpoint, "status", resp.StatusCode)
	return nil
}
