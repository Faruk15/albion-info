package market

import (
	"strings"
	"testing"
)

func TestFormatCurrentPricesTable(t *testing.T) {
	f := NewFormatter()
	got := f.CurrentPrices("Botas de Assassino", 6, 2, []CurrentPriceRow{
		{City: "Bridgewatch", SellMin: 12300, UpdatedAt: "2026-06-26 10:35"},
		{City: "Caerleon", SellMin: 13100, UpdatedAt: "2026-06-26 10:20"},
	})

	if len(got) != 1 {
		t.Fatalf("messages = %d, want 1", len(got))
	}
	msg := got[0]
	for _, want := range []string{"```", "Item: Botas de Assassino | Tier: 6.2", "Bridgewatch", "12.300", "Caerleon", "13.100"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message missing %q:\n%s", want, msg)
		}
	}
}

func TestFormatCityHistoryTable(t *testing.T) {
	f := NewFormatter()
	got := f.CityHistory("Botas de Assassino", 6, 2, "Bridgewatch", HistoryRow{
		Today:       12300,
		SevenDays:   11800,
		FifteenDays: 10500,
		ThirtyDays:  9700,
		Trend:       TrendHigh,
	})

	if len(got) != 1 {
		t.Fatalf("messages = %d, want 1", len(got))
	}
	msg := got[0]
	for _, want := range []string{"Item: Botas de Assassino | Tier: 6.2 | Cidade: Bridgewatch", "Hoje", "7d atras", "12.300", "Alta"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message missing %q:\n%s", want, msg)
		}
	}
}

func TestFormatterKeepsMessagesWithinDiscordLimit(t *testing.T) {
	f := NewFormatter()
	rows := make([]CurrentPriceRow, 0, 100)
	for i := 0; i < 100; i++ {
		rows = append(rows, CurrentPriceRow{City: "Bridgewatch", SellMin: 12300, UpdatedAt: "2026-06-26 10:35"})
	}

	got := f.CurrentPrices("Botas de Assassino", 6, 2, rows)
	for _, msg := range got {
		if len(msg) > DiscordMessageLimit {
			t.Fatalf("message length = %d, want <= %d", len(msg), DiscordMessageLimit)
		}
	}
}
