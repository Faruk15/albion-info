package market

import (
	"fmt"
	"strings"
)

const DiscordMessageLimit = 2000

type Trend string

const (
	TrendHigh      Trend = "Alta"
	TrendLow       Trend = "Queda"
	TrendUndefined Trend = "Estavel/Indefinida"
)

type CurrentPriceRow struct {
	City      string
	SellMin   int
	UpdatedAt string
}

type HistoryRow struct {
	Today       int
	SevenDays   int
	FifteenDays int
	ThirtyDays  int
	Trend       Trend
}

type Formatter struct{}

func NewFormatter() Formatter {
	return Formatter{}
}

func (f Formatter) CurrentPrices(item string, tier int, enchantment int, rows []CurrentPriceRow) []string {
	header := fmt.Sprintf("Item: %s | Tier: %s\n\n%-15s %-12s %s\n", item, tierLabel(tier, enchantment), "Cidade", "Sell Min", "Atualizado")
	return splitTable(header, func(row CurrentPriceRow) string {
		return fmt.Sprintf("%-15s %-12s %s\n", row.City, formatPrice(row.SellMin), row.UpdatedAt)
	}, rows)
}

func (f Formatter) CityHistory(item string, tier int, enchantment int, city string, row HistoryRow) []string {
	body := fmt.Sprintf("Item: %s | Tier: %s | Cidade: %s\n\n", item, tierLabel(tier, enchantment), city)
	body += fmt.Sprintf("%-10s %-11s %-11s %-11s %s\n", "Hoje", "7d atras", "15d atras", "30d atras", "Tendencia")
	body += fmt.Sprintf("%-10s %-11s %-11s %-11s %s\n", formatPrice(row.Today), formatPrice(row.SevenDays), formatPrice(row.FifteenDays), formatPrice(row.ThirtyDays), row.Trend)
	return []string{codeBlock(body)}
}

func splitTable[T any](header string, render func(T) string, rows []T) []string {
	var messages []string
	current := header

	for _, row := range rows {
		line := render(row)
		if len(codeBlock(current+line)) > DiscordMessageLimit && current != header {
			messages = append(messages, codeBlock(current))
			current = header
		}
		current += line
	}

	messages = append(messages, codeBlock(current))
	return messages
}

func codeBlock(body string) string {
	return "```text\n" + strings.TrimRight(body, "\n") + "\n```"
}

func tierLabel(tier int, enchantment int) string {
	if enchantment == 0 {
		return fmt.Sprintf("%d", tier)
	}
	return fmt.Sprintf("%d.%d", tier, enchantment)
}

func formatPrice(value int) string {
	if value <= 0 {
		return "-"
	}
	raw := fmt.Sprintf("%d", value)
	var parts []string
	for len(raw) > 3 {
		parts = append([]string{raw[len(raw)-3:]}, parts...)
		raw = raw[:len(raw)-3]
	}
	parts = append([]string{raw}, parts...)
	return strings.Join(parts, ".")
}
