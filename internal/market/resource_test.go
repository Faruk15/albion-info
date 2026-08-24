package market

import "testing"

func TestResolveResourceAliases(t *testing.T) {
	tests := []struct {
		input string
		want  Resource
	}{
		{input: "madeira", want: Resource{Code: "WOOD", DisplayName: "Madeira"}},
		{input: "troncos", want: Resource{Code: "WOOD", DisplayName: "Madeira"}},
		{input: "pedra", want: Resource{Code: "ROCK", DisplayName: "Pedra"}},
		{input: "minério", want: Resource{Code: "ORE", DisplayName: "Minério"}},
		{input: "minerio", want: Resource{Code: "ORE", DisplayName: "Minério"}},
		{input: "pelego", want: Resource{Code: "HIDE", DisplayName: "Pelego"}},
		{input: "fibra", want: Resource{Code: "FIBER", DisplayName: "Fibra"}},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, ok := ResolveResource(tt.input)
			if !ok {
				t.Fatal("ResolveResource() returned false")
			}
			if got.Code != tt.want.Code || got.DisplayName != tt.want.DisplayName {
				t.Fatalf("ResolveResource() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestBuildResourceItemID(t *testing.T) {
	tests := []struct {
		name        string
		resource    string
		tier        int
		enchantment int
		want        string
	}{
		{name: "plain wood", resource: "madeira", tier: 6, enchantment: 0, want: "T6_WOOD"},
		{name: "enchanted wood", resource: "madeira", tier: 6, enchantment: 2, want: "T6_WOOD_LEVEL2@2"},
		{name: "enchanted ore", resource: "minerio", tier: 5, enchantment: 3, want: "T5_ORE_LEVEL3@3"},
		{name: "pristine rock", resource: "pedra", tier: 4, enchantment: 4, want: "T4_ROCK_LEVEL4@4"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource, ok := ResolveResource(tt.resource)
			if !ok {
				t.Fatalf("ResolveResource(%q) returned false", tt.resource)
			}
			got, err := BuildResourceItemID(resource, tt.tier, tt.enchantment)
			if err != nil {
				t.Fatalf("BuildResourceItemID() returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("BuildResourceItemID() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildResourceItemIDRejectsInvalidResourceTierOrEnchantment(t *testing.T) {
	tests := []struct {
		name        string
		resource    string
		tier        int
		enchantment int
	}{
		{name: "ore tier one does not exist", resource: "minerio", tier: 1, enchantment: 0},
		{name: "fiber tier one does not exist", resource: "fibra", tier: 1, enchantment: 0},
		{name: "enchantment before tier four", resource: "madeira", tier: 3, enchantment: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resource, ok := ResolveResource(tt.resource)
			if !ok {
				t.Fatalf("ResolveResource(%q) returned false", tt.resource)
			}
			if got, err := BuildResourceItemID(resource, tt.tier, tt.enchantment); err == nil {
				t.Fatalf("BuildResourceItemID() = %q, nil error; want error", got)
			}
		})
	}
}
