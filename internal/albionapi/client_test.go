package albionapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientCurrentPricesSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stats/prices/T6_SHOES_LEATHER_SET2@2.json" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("locations") != "Bridgewatch,Caerleon" {
			t.Fatalf("locations = %q", r.URL.Query().Get("locations"))
		}
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, "albion-market-discord-bot") {
			t.Fatalf("User-Agent = %q", ua)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"item_id":"T6_SHOES_LEATHER_SET2@2","city":"Bridgewatch","sell_price_min":12300,"sell_price_min_date":"2026-06-26T10:35:00","sell_price_max":13000,"buy_price_max":10000,"buy_price_max_date":"2026-06-26T10:30:00"}]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	got, err := c.CurrentPrices(context.Background(), "T6_SHOES_LEATHER_SET2@2", []string{"Bridgewatch", "Caerleon"})
	if err != nil {
		t.Fatalf("CurrentPrices() returned error: %v", err)
	}
	if len(got) != 1 || got[0].City != "Bridgewatch" || got[0].SellPriceMin != 12300 {
		t.Fatalf("CurrentPrices() = %#v", got)
	}
}

func TestClientHistorySuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stats/history/T6_SHOES_LEATHER_SET2.json" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("locations") != "Bridgewatch" {
			t.Fatalf("locations = %q", r.URL.Query().Get("locations"))
		}
		if r.URL.Query().Get("time-scale") != "24" {
			t.Fatalf("time-scale = %q", r.URL.Query().Get("time-scale"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"location":"Bridgewatch","item_id":"T6_SHOES_LEATHER_SET2","quality":1,"data":[{"timestamp":"2026-06-25T00:00:00","avg_price":11800,"item_count":3}]}]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	got, err := c.History(context.Background(), "T6_SHOES_LEATHER_SET2", "Bridgewatch", time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("History() returned error: %v", err)
	}
	if len(got) != 1 || len(got[0].Data) != 1 || got[0].Data[0].AvgPrice != 11800 {
		t.Fatalf("History() = %#v", got)
	}
}

func TestClientReturnsErrorForEmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	_, err := c.CurrentPrices(context.Background(), "T4_BAG", []string{"Bridgewatch"})
	if err == nil {
		t.Fatal("expected empty response error")
	}
}

func TestClientReturnsErrorForHTTP500(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "server error", http.StatusInternalServerError)
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	_, err := c.CurrentPrices(context.Background(), "T4_BAG", []string{"Bridgewatch"})
	if err == nil {
		t.Fatal("expected HTTP status error")
	}
}

func TestClientReturnsErrorForInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`not-json`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	_, err := c.CurrentPrices(context.Background(), "T4_BAG", []string{"Bridgewatch"})
	if err == nil {
		t.Fatal("expected JSON error")
	}
}

func TestClientHonorsTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"item_id":"T4_BAG","city":"Bridgewatch"}]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, 5*time.Millisecond)
	_, err := c.CurrentPrices(context.Background(), "T4_BAG", []string{"Bridgewatch"})
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestClientCachesCurrentPrices(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"item_id":"T4_BAG","city":"Bridgewatch","sell_price_min":100}]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	for i := 0; i < 2; i++ {
		got, err := c.CurrentPrices(context.Background(), "T4_BAG", []string{"Bridgewatch"})
		if err != nil {
			t.Fatalf("CurrentPrices() returned error: %v", err)
		}
		if got[0].SellPriceMin != 100 {
			t.Fatalf("SellPriceMin = %d, want 100", got[0].SellPriceMin)
		}
	}

	if calls != 1 {
		t.Fatalf("server calls = %d, want 1", calls)
	}
}

func TestClientCachesHistory(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[{"location":"Bridgewatch","item_id":"T4_BAG","quality":1,"data":[{"timestamp":"2026-06-25T00:00:00","avg_price":100,"item_count":1}]}]`))
	}))
	defer server.Close()

	c := NewClient(server.URL, time.Second)
	start := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 6, 26, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 2; i++ {
		got, err := c.History(context.Background(), "T4_BAG", "Bridgewatch", start, end)
		if err != nil {
			t.Fatalf("History() returned error: %v", err)
		}
		if got[0].Data[0].AvgPrice != 100 {
			t.Fatalf("AvgPrice = %d, want 100", got[0].Data[0].AvgPrice)
		}
	}

	if calls != 1 {
		t.Fatalf("server calls = %d, want 1", calls)
	}
}
