package resolver

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNormalizeLowercasesTrimsCollapsesSpacesAndRemovesAccents(t *testing.T) {
	got := Normalize("  Botas   de  Assassíno  ")
	want := "botas de assassino"
	if got != want {
		t.Fatalf("Normalize() = %q, want %q", got, want)
	}
}

func TestCityResolverRecognizesAliases(t *testing.T) {
	r := NewCityResolver()
	tests := map[string]string{
		"bridge":        "Bridgewatch",
		"bw":            "Bridgewatch",
		"fort sterling": "Fort Sterling",
		"fortsterling":  "Fort Sterling",
		"fs":            "Fort Sterling",
		"bm":            "Black Market",
		"black market":  "Black Market",
		"brec":          "Brecilien",
	}

	for input, want := range tests {
		got, ok := r.Resolve(input)
		if !ok {
			t.Fatalf("Resolve(%q) returned false", input)
		}
		if got != want {
			t.Fatalf("Resolve(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCityResolverSuggestsTypo(t *testing.T) {
	r := NewCityResolver()

	got := r.Suggest("briedwatch")
	if len(got) == 0 || got[0] != "Bridgewatch" {
		t.Fatalf("Suggest() = %#v, want Bridgewatch first", got)
	}
}

func TestCityResolverReturnsOptionsForInvalidCity(t *testing.T) {
	r := NewCityResolver()

	if _, ok := r.Resolve("unknown"); ok {
		t.Fatal("Resolve() returned true for invalid city")
	}

	got := r.Options()
	want := []string{"Bridgewatch", "Caerleon", "Fort Sterling", "Lymhurst", "Martlock", "Thetford", "Brecilien", "Black Market"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Options() = %#v, want %#v", got, want)
	}
}

type fakeMetadataSource struct {
	data  []byte
	calls int
}

func (s *fakeMetadataSource) Fetch(ctx context.Context) ([]byte, error) {
	s.calls++
	return s.data, nil
}

func TestItemResolverFindsLocalizedName(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(itemFixture)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	got, ok := r.Resolve("botas de assassino")
	if !ok {
		t.Fatal("Resolve() returned false")
	}
	if got != "SHOES_LEATHER_SET2" {
		t.Fatalf("Resolve() = %q, want SHOES_LEATHER_SET2", got)
	}
}

func TestItemResolverStripsTierAndEnchantmentFromMetadataUniqueName(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(`[
		{"UniqueName":"T4_SHOES_LEATHER_SET2","LocalizedNames":{"PT-BR":"Botas do Assassino"}},
		{"UniqueName":"T4_SHOES_LEATHER_SET2@4","LocalizedNames":{"PT-BR":"Botas do Assassino"}},
		{"UniqueName":"T8_SHOES_LEATHER_SET2@4","LocalizedNames":{"PT-BR":"Botas do Assassino"}}
	]`)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	got, ok := r.Resolve("botas do assassino")
	if !ok {
		t.Fatal("Resolve() returned false")
	}
	if got != "SHOES_LEATHER_SET2" {
		t.Fatalf("Resolve() = %q, want SHOES_LEATHER_SET2", got)
	}
}

func TestItemResolverPrefersRegularEquipmentOverVanityDuplicateName(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(`[
		{"UniqueName":"T4_SHOES_LEATHER_SET3","LocalizedNames":{"PT-BR":"Sapatos de Assassino do Adepto"}},
		{"UniqueName":"T8_UNIQUE_SHOES_VANITY_ASSASSIN","LocalizedNames":{"PT-BR":"Botas do Assassino"}}
	]`)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	got, ok := r.Resolve("botas do assassino")
	if !ok {
		t.Fatal("Resolve() returned false")
	}
	if got != "SHOES_LEATHER_SET3" {
		t.Fatalf("Resolve() = %q, want SHOES_LEATHER_SET3", got)
	}
}

func TestItemResolverAcceptsShortPortugueseEquipmentAliases(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(`[
		{"UniqueName":"T4_SHOES_LEATHER_SET3","LocalizedNames":{"PT-BR":"Sapatos de Assassino do Adepto"}}
	]`)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	tests := []string{
		"sapatos de assassino",
		"botas de assassino",
		"botas do assassino",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			got, ok := r.Resolve(input)
			if !ok {
				t.Fatal("Resolve() returned false")
			}
			if got != "SHOES_LEATHER_SET3" {
				t.Fatalf("Resolve() = %q, want SHOES_LEATHER_SET3", got)
			}
		})
	}
}

func TestItemResolverNormalizesAccentedInput(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(itemFixture)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	got, ok := r.Resolve("  Botas de Assassíno ")
	if !ok || got != "SHOES_LEATHER_SET2" {
		t.Fatalf("Resolve() = %q, %v; want SHOES_LEATHER_SET2, true", got, ok)
	}
}

func TestItemResolverReturnsSuggestionsForMissingItem(t *testing.T) {
	dir := t.TempDir()
	source := &fakeMetadataSource{data: []byte(itemFixture)}
	r := NewItemResolver(filepath.Join(dir, "items.json"), source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	got := r.Suggest("botas assassino", 5)
	if len(got) == 0 || got[0] != "Botas de Assassino" {
		t.Fatalf("Suggest() = %#v, want Botas de Assassino first", got)
	}
}

func TestItemResolverLoadsFromCacheBeforeDownloading(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "items.json")
	if err := os.WriteFile(path, []byte(itemFixture), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	source := &fakeMetadataSource{data: []byte(`[]`)}
	r := NewItemResolver(path, source)

	if err := r.Load(context.Background()); err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if source.calls != 0 {
		t.Fatalf("Fetch() calls = %d, want 0", source.calls)
	}
	if _, ok := r.Resolve("botas de assassino"); !ok {
		t.Fatal("Resolve() from cached metadata returned false")
	}
}

const itemFixture = `[
  {
    "UniqueName": "T4_SHOES_LEATHER_SET2",
    "LocalizedNames": {
      "EN-US": "Assassin Shoes",
      "PT-BR": "Botas de Assassino"
    }
  },
  {
    "UniqueName": "T4_HEAD_LEATHER_SET2",
    "LocalizedNames": {
      "EN-US": "Assassin Hood",
      "PT-BR": "Capuz de Assassino"
    }
  }
]`
