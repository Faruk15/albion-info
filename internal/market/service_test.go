package market

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"albion-info/internal/albionapi"
	"albion-info/internal/parser"
	"albion-info/internal/resolver"
)

func joinResponseContent(responses []Response) string {
	parts := make([]string, 0, len(responses))
	for _, response := range responses {
		parts = append(parts, response.Content)
	}
	return strings.Join(parts, "\n")
}

type fakeItems struct {
	id string
	ok bool
}

func (f fakeItems) Resolve(name string) (string, bool) { return f.id, f.ok }
func (f fakeItems) Suggest(name string, limit int) []string {
	return []string{"Botas de Assassino"}
}

type fakeAPI struct {
	current []albionapi.CurrentPrice
	history []albionapi.HistoryEntry
	err     error
	itemIDs []string
}

func (f *fakeAPI) CurrentPrices(ctx context.Context, itemID string, locations []string) ([]albionapi.CurrentPrice, error) {
	f.itemIDs = append(f.itemIDs, itemID)
	if f.err != nil {
		return nil, f.err
	}
	return f.current, nil
}

func (f *fakeAPI) History(ctx context.Context, itemID string, location string, start, end time.Time) ([]albionapi.HistoryEntry, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.history, nil
}

func TestServiceCurrentPricesAllCities(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{
			{City: "Bridgewatch", SellPriceMin: 12300, SellPriceMinDate: "2026-06-26T10:35:00"},
			{City: "Caerleon", SellPriceMin: 13100, SellPriceMinDate: "2026-06-26T10:20:00"},
		},
	}
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), api, NewFormatter(), time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC))

	got, err := service.Handle(context.Background(), "!market botas de assassino 6.2")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	msg := joinResponseContent(got)
	if !strings.Contains(msg, "T6") && !strings.Contains(msg, "Tier: 6.2") {
		t.Fatalf("message missing tier info: %s", msg)
	}
	if !strings.Contains(msg, "Bridgewatch") || !strings.Contains(msg, "12.300") {
		t.Fatalf("message missing current prices: %s", msg)
	}
	if got[0].ImageURL != "https://render.albiononline.com/v1/item/T6_SHOES_LEATHER_SET2@2.png" {
		t.Fatalf("ImageURL = %q", got[0].ImageURL)
	}
}

func TestServiceCurrentPricesCollapsesQualitiesAndIgnoresZeroSellPrices(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{
			{City: "Bridgewatch", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
			{City: "Bridgewatch", SellPriceMin: 6500, SellPriceMinDate: "2026-06-26T11:35:00"},
			{City: "Bridgewatch", SellPriceMin: 6000, SellPriceMinDate: "2026-06-26T10:35:00"},
			{City: "Caerleon", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
		},
	}
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), api, NewFormatter(), time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC))

	got, err := service.Handle(context.Background(), "!market botas de assassino")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	msg := joinResponseContent(got)
	if strings.Count(msg, "Bridgewatch") != 1 {
		t.Fatalf("Bridgewatch rows = %d, want 1:\n%s", strings.Count(msg, "Bridgewatch"), msg)
	}
	if !strings.Contains(msg, "6.000") {
		t.Fatalf("message missing lowest positive price:\n%s", msg)
	}
	if strings.Contains(msg, "0001-01-01") {
		t.Fatalf("message includes zero date:\n%s", msg)
	}
}

func TestServiceCurrentPricesReturnsNotFoundWhenNoCityHasSellPrice(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{
			{City: "Bridgewatch", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
			{City: "Caerleon", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
			{City: "Fort Sterling", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
		},
	}
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), api, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market botas de assassino")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("responses = %#v, want exactly one message", got)
	}
	if !strings.Contains(got[0].Content, "Nao encontrei venda") {
		t.Fatalf("message = %q, want not found sale message", got[0].Content)
	}
	if strings.Contains(got[0].Content, "Bridgewatch") || strings.Contains(got[0].Content, "Sell Min") {
		t.Fatalf("message should not include empty city table:\n%s", got[0].Content)
	}
	if got[0].ImageURL != "https://render.albiononline.com/v1/item/T4_SHOES_LEATHER_SET2.png" {
		t.Fatalf("ImageURL = %q", got[0].ImageURL)
	}
}

func TestServiceDoesNotInheritEnchantmentFromResolverBaseID(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{{City: "Bridgewatch", SellPriceMin: 6000, SellPriceMinDate: "2026-06-26T10:35:00"}},
	}
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), api, NewFormatter(), time.Now())

	_, err := service.Handle(context.Background(), "!market botas do assassino")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(api.itemIDs) != 1 || api.itemIDs[0] != "T4_SHOES_LEATHER_SET2" {
		t.Fatalf("itemIDs = %#v, want T4_SHOES_LEATHER_SET2", api.itemIDs)
	}
}

func TestServiceBuildsResourceItemIDWithoutItemResolver(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{{City: "Lymhurst", SellPriceMin: 1185, SellPriceMinDate: "2026-06-26T15:50:00"}},
	}
	service := NewService(fakeItems{ok: false}, resolver.NewCityResolver(), api, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market fibra 6.2")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(api.itemIDs) != 1 || api.itemIDs[0] != "T6_FIBER_LEVEL2@2" {
		t.Fatalf("itemIDs = %#v, want T6_FIBER_LEVEL2@2", api.itemIDs)
	}
	if !strings.Contains(joinResponseContent(got), "Fibra") {
		t.Fatalf("response = %#v, want resource display name", got)
	}
	if got[0].ImageURL != "https://render.albiononline.com/v1/item/T6_FIBER_LEVEL2@2.png" {
		t.Fatalf("ImageURL = %q", got[0].ImageURL)
	}
}

func TestServiceAllowsRockPristineEvenWhenAPIHasNoRows(t *testing.T) {
	api := &fakeAPI{}
	service := NewService(fakeItems{ok: false}, resolver.NewCityResolver(), api, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market pedra 4.4")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(api.itemIDs) != 1 || api.itemIDs[0] != "T4_ROCK_LEVEL4@4" {
		t.Fatalf("itemIDs = %#v, want T4_ROCK_LEVEL4@4", api.itemIDs)
	}
	if len(got) == 0 || !strings.Contains(got[0].Content, "Nao consegui consultar") {
		t.Fatalf("message = %#v", got)
	}
	if got[0].ImageURL != "https://render.albiononline.com/v1/item/T4_ROCK_LEVEL4@4.png" {
		t.Fatalf("ImageURL = %q", got[0].ImageURL)
	}
}

func TestServiceCityHistoryIncludesTrend(t *testing.T) {
	api := &fakeAPI{
		current: []albionapi.CurrentPrice{
			{City: "Bridgewatch", SellPriceMin: 0, SellPriceMinDate: "0001-01-01T00:00:00"},
			{City: "Bridgewatch", SellPriceMin: 12300, SellPriceMinDate: "2026-06-26T10:35:00"},
		},
		history: []albionapi.HistoryEntry{{
			Location: "Bridgewatch",
			Data: []albionapi.HistoryBucket{
				{Timestamp: "2026-06-19T00:00:00", AvgPrice: 11800},
				{Timestamp: "2026-06-11T00:00:00", AvgPrice: 10500},
				{Timestamp: "2026-05-27T00:00:00", AvgPrice: 9700},
			},
		}},
	}
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), api, NewFormatter(), time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC))

	got, err := service.Handle(context.Background(), "!market botas de assassino 6.2 bridgewatch")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	msg := joinResponseContent(got)
	for _, want := range []string{"Bridgewatch", "12.300", "11.800", "9.700", "Alta"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("message missing %q:\n%s", want, msg)
		}
	}
}

func TestServiceMissingDataReturnsFriendlyMessage(t *testing.T) {
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), &fakeAPI{err: errors.New("api down")}, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market botas de assassino")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(got) == 0 || !strings.Contains(got[0].Content, "Nao consegui consultar") {
		t.Fatalf("message = %#v", got)
	}
}

func TestServiceItemNotFoundReturnsSuggestion(t *testing.T) {
	service := NewService(fakeItems{ok: false}, resolver.NewCityResolver(), &fakeAPI{}, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market bota assassino")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(got) == 0 || !strings.Contains(got[0].Content, "Botas de Assassino") {
		t.Fatalf("message = %#v", got)
	}
}

func TestTrendHighLowAndUndefined(t *testing.T) {
	tests := []struct {
		name   string
		today  int
		thirty int
		want   Trend
	}{
		{name: "high", today: 2, thirty: 1, want: TrendHigh},
		{name: "low", today: 1, thirty: 2, want: TrendLow},
		{name: "equal", today: 1, thirty: 1, want: TrendUndefined},
		{name: "missing", today: 1, thirty: 0, want: TrendUndefined},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CalculateTrend(tt.today, tt.thirty); got != tt.want {
				t.Fatalf("CalculateTrend() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestServiceInvalidInputReturnsFriendlyMessage(t *testing.T) {
	service := NewService(fakeItems{id: "SHOES_LEATHER_SET2", ok: true}, resolver.NewCityResolver(), &fakeAPI{}, NewFormatter(), time.Now())

	got, err := service.Handle(context.Background(), "!market botas de assassino 9")
	if err != nil {
		t.Fatalf("Handle() returned error: %v", err)
	}
	if len(got) == 0 || !strings.Contains(got[0].Content, parser.ErrInvalidTier.Error()) {
		t.Fatalf("message = %#v", got)
	}
}
