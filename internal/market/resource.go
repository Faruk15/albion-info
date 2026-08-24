package market

import (
	"errors"
	"fmt"

	"albion-info/internal/resolver"
)

var ErrInvalidResource = errors.New("recurso invalido para tier/encantamento informado")

type Resource struct {
	Code        string
	DisplayName string
	MinTier     int
	MaxEnchant  int
}

func ResolveResource(input string) (Resource, bool) {
	resources := map[string]Resource{
		"madeira": {Code: "WOOD", DisplayName: "Madeira", MinTier: 1, MaxEnchant: 4},
		"troncos": {Code: "WOOD", DisplayName: "Madeira", MinTier: 1, MaxEnchant: 4},
		"lenha":   {Code: "WOOD", DisplayName: "Madeira", MinTier: 1, MaxEnchant: 4},

		"pedra": {Code: "ROCK", DisplayName: "Pedra", MinTier: 1, MaxEnchant: 4},
		"rocha": {Code: "ROCK", DisplayName: "Pedra", MinTier: 1, MaxEnchant: 4},

		"minerio": {Code: "ORE", DisplayName: "Minério", MinTier: 2, MaxEnchant: 4},

		"pelego": {Code: "HIDE", DisplayName: "Pelego", MinTier: 1, MaxEnchant: 4},
		"couro":  {Code: "HIDE", DisplayName: "Pelego", MinTier: 1, MaxEnchant: 4},

		"fibra":   {Code: "FIBER", DisplayName: "Fibra", MinTier: 2, MaxEnchant: 4},
		"algodao": {Code: "FIBER", DisplayName: "Fibra", MinTier: 2, MaxEnchant: 4},
	}

	resource, ok := resources[resolver.Normalize(input)]
	return resource, ok
}

func BuildResourceItemID(resource Resource, tier int, enchantment int) (string, error) {
	if tier < resource.MinTier || tier > 8 {
		return "", ErrInvalidResource
	}
	if enchantment == 0 {
		return fmt.Sprintf("T%d_%s", tier, resource.Code), nil
	}
	if tier < 4 || enchantment < 1 || enchantment > resource.MaxEnchant {
		return "", ErrInvalidResource
	}
	return fmt.Sprintf("T%d_%s_LEVEL%d@%d", tier, resource.Code, enchantment, enchantment), nil
}
