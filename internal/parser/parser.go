package parser

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"
)

var (
	ErrInvalidCommand     = errors.New("invalid command")
	ErrEmptyItem          = errors.New("item name is required")
	ErrInvalidTier        = errors.New("invalid tier")
	ErrInvalidEnchantment = errors.New("invalid enchantment")
	ErrInvalidCity        = errors.New("invalid city")
)

type Query struct {
	Help        bool
	ItemName    string
	Tier        int
	Enchantment int
	City        string
}

type CityResolver interface {
	Resolve(input string) (string, bool)
}

func Parse(input string, cities CityResolver) (Query, error) {
	slog.Info("command_parse_started", "flow", "parse", "input", input)
	fields := strings.Fields(strings.TrimSpace(input))
	if len(fields) == 0 || fields[0] != "!market" {
		slog.Info("command_parse_failed", "flow", "parse", "reason", "invalid_command")
		return Query{}, ErrInvalidCommand
	}
	if len(fields) == 1 {
		slog.Info("command_parse_failed", "flow", "parse", "reason", "empty_item")
		return Query{}, ErrEmptyItem
	}
	if len(fields) == 2 && strings.EqualFold(fields[1], "help") {
		slog.Info("command_parse_completed", "flow", "parse", "help", true)
		return Query{Help: true, Tier: 4}, nil
	}

	tokens := append([]string(nil), fields[1:]...)
	query := Query{Tier: 4}

	if len(tokens) >= 2 {
		if city, ok := cities.Resolve(strings.Join(tokens[len(tokens)-2:], " ")); ok {
			query.City = city
			tokens = tokens[:len(tokens)-2]
		}
	}
	if query.City == "" && len(tokens) >= 2 {
		if city, ok := cities.Resolve(tokens[len(tokens)-1]); ok {
			query.City = city
			tokens = tokens[:len(tokens)-1]
		} else if looksLikeCityCandidate(tokens[len(tokens)-1]) && hasTierBefore(tokens) {
			slog.Info("command_parse_failed", "flow", "parse", "reason", "invalid_city", "city_input", tokens[len(tokens)-1])
			return Query{}, ErrInvalidCity
		}
	}

	if len(tokens) == 0 {
		slog.Info("command_parse_failed", "flow", "parse", "reason", "empty_item")
		return Query{}, ErrEmptyItem
	}

	if tier, enchantment, ok, err := parseTier(tokens[len(tokens)-1]); ok || err != nil {
		if err != nil {
			slog.Info("command_parse_failed", "flow", "parse", "reason", err.Error())
			return Query{}, err
		}
		query.Tier = tier
		query.Enchantment = enchantment
		tokens = tokens[:len(tokens)-1]
	}

	if len(tokens) == 0 {
		slog.Info("command_parse_failed", "flow", "parse", "reason", "empty_item")
		return Query{}, ErrEmptyItem
	}
	query.ItemName = strings.Join(tokens, " ")
	slog.Info("command_parse_completed",
		"flow", "parse",
		"item", query.ItemName,
		"tier", query.Tier,
		"enchantment", query.Enchantment,
		"city", query.City,
	)
	return query, nil
}

func parseTier(token string) (int, int, bool, error) {
	if strings.Count(token, ".") > 1 {
		return 0, 0, true, ErrInvalidTier
	}
	if !isNumericTierToken(token) {
		return 0, 0, false, nil
	}

	parts := strings.Split(token, ".")
	tier, err := strconv.Atoi(parts[0])
	if err != nil || tier < 1 || tier > 8 {
		return 0, 0, true, ErrInvalidTier
	}
	enchantment := 0
	if len(parts) == 2 {
		if parts[1] == "" {
			return 0, 0, true, ErrInvalidEnchantment
		}
		enchantment, err = strconv.Atoi(parts[1])
		if err != nil || enchantment < 0 || enchantment > 4 {
			return 0, 0, true, ErrInvalidEnchantment
		}
	}
	return tier, enchantment, true, nil
}

func isNumericTierToken(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if r == '.' {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func hasTierBefore(tokens []string) bool {
	if len(tokens) < 2 {
		return false
	}
	_, _, ok, err := parseTier(tokens[len(tokens)-2])
	return ok && err == nil
}

func looksLikeCityCandidate(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if r < '0' || r > '9' {
			return true
		}
	}
	return false
}
