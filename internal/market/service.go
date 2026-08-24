package market

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"albion-info/internal/albionapi"
	"albion-info/internal/parser"
	"albion-info/internal/resolver"
)

type ItemResolver interface {
	Resolve(name string) (string, bool)
	Suggest(name string, limit int) []string
}

type CityResolver interface {
	parser.CityResolver
	Options() []string
	Suggest(input string) []string
}

type AlbionAPI interface {
	CurrentPrices(ctx context.Context, itemID string, locations []string) ([]albionapi.CurrentPrice, error)
	History(ctx context.Context, itemID string, location string, start, end time.Time) ([]albionapi.HistoryEntry, error)
}

type Service struct {
	items     ItemResolver
	cities    CityResolver
	api       AlbionAPI
	formatter Formatter
	now       func() time.Time
}

func NewService(items ItemResolver, cities CityResolver, api AlbionAPI, formatter Formatter, now time.Time) *Service {
	return &Service{
		items:     items,
		cities:    cities,
		api:       api,
		formatter: formatter,
		now: func() time.Time {
			if now.IsZero() {
				return time.Now()
			}
			return now
		},
	}
}

func (s *Service) Handle(ctx context.Context, message string) ([]Response, error) {
	slog.Info("market_handle_started", "flow", "market_service", "message", message)
	query, err := parser.Parse(message, s.cities)
	if err != nil {
		slog.Info("market_validation_failed", "flow", "market_service", "error", err)
		return []Response{textResponse(s.validationMessage(err))}, nil
	}
	if query.Help {
		slog.Info("market_help_requested", "flow", "market_service")
		return []Response{textResponse(HelpMessage(s.cities.Options()))}, nil
	}

	if resource, ok := ResolveResource(query.ItemName); ok {
		itemID, err := BuildResourceItemID(resource, query.Tier, query.Enchantment)
		if err != nil {
			slog.Info("market_resource_invalid", "flow", "market_service", "resource", resource.DisplayName, "tier", query.Tier, "enchantment", query.Enchantment, "error", err)
			return []Response{textResponse(resourceValidationMessage(resource))}, nil
		}
		slog.Info("market_resource_resolved",
			"flow", "market_service",
			"item", query.ItemName,
			"resource", resource.DisplayName,
			"resource_code", resource.Code,
			"item_id", itemID,
			"tier", query.Tier,
			"enchantment", query.Enchantment,
			"city", query.City,
		)
		query.ItemName = resource.DisplayName
		if query.City == "" {
			return s.currentPrices(ctx, query, itemID)
		}
		return s.cityHistory(ctx, query, itemID)
	}

	baseID, ok := s.items.Resolve(query.ItemName)
	if !ok {
		slog.Info("market_item_not_found", "flow", "market_service", "item", query.ItemName)
		return []Response{textResponse(s.itemNotFoundMessage(query.ItemName))}, nil
	}

	itemID := BuildItemID(baseID, query.Tier, query.Enchantment)
	slog.Info("market_item_resolved",
		"flow", "market_service",
		"item", query.ItemName,
		"base_id", baseID,
		"item_id", itemID,
		"tier", query.Tier,
		"enchantment", query.Enchantment,
		"city", query.City,
	)
	if query.City == "" {
		return s.currentPrices(ctx, query, itemID)
	}
	return s.cityHistory(ctx, query, itemID)
}

func (s *Service) currentPrices(ctx context.Context, query parser.Query, itemID string) ([]Response, error) {
	slog.Info("market_current_prices_started", "flow", "market_service", "item_id", itemID, "locations", strings.Join(s.cities.Options(), ","))
	prices, err := s.api.CurrentPrices(ctx, itemID, s.cities.Options())
	if err != nil || len(prices) == 0 {
		slog.Error("market_current_prices_failed", "flow", "market_service", "item_id", itemID, "records", len(prices), "error", err)
		return []Response{responseWithItemImage("Nao consegui consultar os precos agora. Os dados do Albion Online Data Project podem estar ausentes ou indisponiveis.", itemID)}, nil
	}
	slog.Info("market_current_prices_raw_received", "flow", "market_service", "item_id", itemID, "records", len(prices))

	rows := make([]CurrentPriceRow, 0, len(s.cities.Options()))
	bestByCity := bestCurrentPricesByCity(prices)
	if len(bestByCity) == 0 {
		slog.Info("market_current_prices_no_sales_found", "flow", "market_service", "item_id", itemID, "records", len(prices), "image_url", ItemImageURL(itemID))
		return []Response{responseWithItemImage(noSalesFoundMessage(titleCase(query.ItemName), query.Tier, query.Enchantment), itemID)}, nil
	}
	for _, city := range s.cities.Options() {
		price, ok := bestByCity[city]
		if !ok {
			slog.Info("market_city_price_missing", "flow", "market_service", "item_id", itemID, "city", city)
			rows = append(rows, CurrentPriceRow{City: city, UpdatedAt: "-"})
			continue
		}
		slog.Info("market_city_price_selected", "flow", "market_service", "item_id", itemID, "city", city, "sell_min", price.SellPriceMin, "updated_at", price.SellPriceMinDate)
		rows = append(rows, CurrentPriceRow{
			City:      price.City,
			SellMin:   price.SellPriceMin,
			UpdatedAt: formatAPIDate(price.SellPriceMinDate),
		})
	}
	messages := s.formatter.CurrentPrices(titleCase(query.ItemName), query.Tier, query.Enchantment, rows)
	responses := responsesWithItemImage(messages, itemID)
	slog.Info("market_current_prices_completed", "flow", "market_service", "item_id", itemID, "rows", len(rows), "messages", len(responses), "image_url", ItemImageURL(itemID))
	return responses, nil
}

func (s *Service) cityHistory(ctx context.Context, query parser.Query, itemID string) ([]Response, error) {
	slog.Info("market_city_history_started", "flow", "market_service", "item_id", itemID, "city", query.City)
	prices, err := s.api.CurrentPrices(ctx, itemID, []string{query.City})
	if err != nil || len(prices) == 0 {
		slog.Error("market_city_current_price_failed", "flow", "market_service", "item_id", itemID, "city", query.City, "records", len(prices), "error", err)
		return []Response{responseWithItemImage("Nao consegui consultar os precos agora. Os dados do Albion Online Data Project podem estar ausentes ou indisponiveis.", itemID)}, nil
	}
	bestByCity := bestCurrentPricesByCity(prices)
	today := 0
	if price, ok := bestByCity[query.City]; ok {
		today = price.SellPriceMin
	}
	slog.Info("market_city_current_price_selected", "flow", "market_service", "item_id", itemID, "city", query.City, "today", today)

	now := s.now()
	start := now.AddDate(0, 0, -31)
	history, err := s.api.History(ctx, itemID, query.City, start, now)
	if err != nil || len(history) == 0 {
		slog.Error("market_city_history_missing", "flow", "market_service", "item_id", itemID, "city", query.City, "records", len(history), "error", err)
		row := HistoryRow{Today: today, Trend: TrendUndefined}
		messages := s.formatter.CityHistory(titleCase(query.ItemName), query.Tier, query.Enchantment, query.City, row)
		responses := responsesWithItemImage(messages, itemID)
		slog.Info("market_city_history_completed", "flow", "market_service", "item_id", itemID, "city", query.City, "messages", len(responses), "trend", row.Trend, "image_url", ItemImageURL(itemID))
		return responses, nil
	}
	slog.Info("market_city_history_raw_received", "flow", "market_service", "item_id", itemID, "city", query.City, "records", len(history), "buckets", len(history[0].Data))

	row := HistoryRow{
		Today:       today,
		SevenDays:   closestPrice(history[0].Data, now.AddDate(0, 0, -7)),
		FifteenDays: closestPrice(history[0].Data, now.AddDate(0, 0, -15)),
		ThirtyDays:  closestPrice(history[0].Data, now.AddDate(0, 0, -30)),
	}
	row.Trend = CalculateTrend(row.Today, row.ThirtyDays)

	messages := s.formatter.CityHistory(titleCase(query.ItemName), query.Tier, query.Enchantment, query.City, row)
	responses := responsesWithItemImage(messages, itemID)
	slog.Info("market_city_history_completed",
		"flow", "market_service",
		"item_id", itemID,
		"city", query.City,
		"today", row.Today,
		"seven_days", row.SevenDays,
		"fifteen_days", row.FifteenDays,
		"thirty_days", row.ThirtyDays,
		"trend", row.Trend,
		"messages", len(responses),
		"image_url", ItemImageURL(itemID),
	)
	return responses, nil
}

func BuildItemID(baseID string, tier int, enchantment int) string {
	id := fmt.Sprintf("T%d_%s", tier, baseID)
	if enchantment > 0 {
		id = fmt.Sprintf("%s@%d", id, enchantment)
	}
	return id
}

func CalculateTrend(today int, thirtyDays int) Trend {
	if today == 0 || thirtyDays == 0 || today == thirtyDays {
		return TrendUndefined
	}
	if today > thirtyDays {
		return TrendHigh
	}
	return TrendLow
}

func bestCurrentPricesByCity(prices []albionapi.CurrentPrice) map[string]albionapi.CurrentPrice {
	best := map[string]albionapi.CurrentPrice{}
	for _, price := range prices {
		if price.SellPriceMin <= 0 {
			slog.Debug("market_price_candidate_ignored", "flow", "market_service", "item_id", price.ItemID, "city", price.City, "sell_min", price.SellPriceMin, "updated_at", price.SellPriceMinDate)
			continue
		}
		current, ok := best[price.City]
		if !ok || price.SellPriceMin < current.SellPriceMin {
			slog.Debug("market_price_candidate_selected", "flow", "market_service", "item_id", price.ItemID, "city", price.City, "sell_min", price.SellPriceMin, "updated_at", price.SellPriceMinDate)
			best[price.City] = price
		}
	}
	return best
}

func HelpMessage(cities []string) string {
	return "Uso:\n" +
		"!market <nome do item> [tier]\n" +
		"!market <nome do item> [tier.encantamento] [cidade]\n\n" +
		"Recursos: madeira, pedra, minerio, pelego, fibra\n\n" +
		"Exemplos:\n" +
		"!market botas de assassino\n" +
		"!market botas de assassino 6\n" +
		"!market botas de assassino 6.2\n" +
		"!market madeira 6.2\n" +
		"!market botas de assassino 6.2 bridgewatch\n\n" +
		"Se o tier nao for informado, uso Tier 4. Encantamento usa ponto: 6.2 = Tier 6 encantamento 2.\n" +
		"Cidades: " + strings.Join(cities, ", ")
}

func resourceValidationMessage(resource Resource) string {
	return fmt.Sprintf("recurso invalido para tier/encantamento informado. %s aceita tiers %d-8", resource.DisplayName, resource.MinTier)
}

func noSalesFoundMessage(item string, tier int, enchantment int) string {
	return fmt.Sprintf("Nao encontrei venda para %s Tier %s em nenhuma loja consultada.", item, tierLabel(tier, enchantment))
}

func (s *Service) validationMessage(err error) string {
	switch {
	case errors.Is(err, parser.ErrInvalidCity):
		return "Cidade invalida. Exemplos: bridgewatch, fort sterling, black market. Cidades aceitas: " + strings.Join(s.cities.Options(), ", ")
	case errors.Is(err, parser.ErrInvalidTier), errors.Is(err, parser.ErrInvalidEnchantment):
		return fmt.Sprintf("%s. Use exemplos como: !market botas de assassino, !market botas de assassino 6, !market botas de assassino 6.2, !market botas de assassino 6.2 bridgewatch", err)
	case errors.Is(err, parser.ErrEmptyItem):
		return "Informe o nome do item. Exemplo: !market botas de assassino"
	default:
		return "Comando invalido. Use !market help para ver exemplos."
	}
}

func (s *Service) itemNotFoundMessage(item string) string {
	msg := fmt.Sprintf("Nao encontrei o item %q. Verifique o nome digitado.", item)
	suggestions := s.items.Suggest(item, 5)
	if len(suggestions) > 0 {
		msg += " Sugestoes: " + strings.Join(suggestions, ", ")
	}
	return msg
}

func closestPrice(buckets []albionapi.HistoryBucket, target time.Time) int {
	bestIndex := -1
	var bestDistance time.Duration
	for i, bucket := range buckets {
		t, err := time.Parse("2006-01-02T15:04:05", bucket.Timestamp)
		if err != nil {
			continue
		}
		distance := target.Sub(t)
		if distance < 0 {
			distance = -distance
		}
		if bestIndex == -1 || distance < bestDistance {
			bestIndex = i
			bestDistance = distance
		}
	}
	if bestIndex == -1 {
		return 0
	}
	return buckets[bestIndex].AvgPrice
}

func formatAPIDate(value string) string {
	if value == "" || strings.HasPrefix(value, "0001-01-01") {
		return "-"
	}
	t, err := time.Parse("2006-01-02T15:04:05", value)
	if err != nil {
		return value
	}
	return t.Format("2006-01-02 15:04")
}

func titleCase(value string) string {
	words := strings.Fields(resolver.Normalize(value))
	for i, word := range words {
		if word == "" {
			continue
		}
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}
