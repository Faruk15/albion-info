package parser

import (
	"errors"
	"testing"

	"albion-info/internal/resolver"
)

func TestParseMarketCommandExamples(t *testing.T) {
	cities := resolver.NewCityResolver()
	tests := []struct {
		name  string
		input string
		want  Query
	}{
		{
			name:  "item only",
			input: "!market botas de assassino",
			want:  Query{ItemName: "botas de assassino", Tier: 4, Enchantment: 0},
		},
		{
			name:  "with tier",
			input: "!market botas de assassino 6",
			want:  Query{ItemName: "botas de assassino", Tier: 6, Enchantment: 0},
		},
		{
			name:  "with enchantment",
			input: "!market botas de assassino 6.2",
			want:  Query{ItemName: "botas de assassino", Tier: 6, Enchantment: 2},
		},
		{
			name:  "with city",
			input: "!market botas de assassino 6.2 bridgewatch",
			want:  Query{ItemName: "botas de assassino", Tier: 6, Enchantment: 2, City: "Bridgewatch"},
		},
		{
			name:  "with two-word city",
			input: "!market botas de assassino 6 black market",
			want:  Query{ItemName: "botas de assassino", Tier: 6, Enchantment: 0, City: "Black Market"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input, cities)
			if err != nil {
				t.Fatalf("Parse() returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("Parse() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseMarketHelp(t *testing.T) {
	got, err := Parse("!market help", resolver.NewCityResolver())
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}
	if !got.Help {
		t.Fatalf("Help = false, want true")
	}
}

func TestParseRejectsInvalidTier(t *testing.T) {
	_, err := Parse("!market botas de assassino 9", resolver.NewCityResolver())
	if !errors.Is(err, ErrInvalidTier) {
		t.Fatalf("error = %v, want ErrInvalidTier", err)
	}
}

func TestParseRejectsInvalidEnchantment(t *testing.T) {
	_, err := Parse("!market botas de assassino 6.5", resolver.NewCityResolver())
	if !errors.Is(err, ErrInvalidEnchantment) {
		t.Fatalf("error = %v, want ErrInvalidEnchantment", err)
	}
}

func TestParseRejectsInvalidCity(t *testing.T) {
	_, err := Parse("!market botas de assassino 6.2 nowhere", resolver.NewCityResolver())
	if !errors.Is(err, ErrInvalidCity) {
		t.Fatalf("error = %v, want ErrInvalidCity", err)
	}
}

func TestParseRejectsEmptyItem(t *testing.T) {
	_, err := Parse("!market", resolver.NewCityResolver())
	if !errors.Is(err, ErrEmptyItem) {
		t.Fatalf("error = %v, want ErrEmptyItem", err)
	}
}
