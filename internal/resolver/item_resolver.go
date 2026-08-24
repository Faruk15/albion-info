package resolver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ItemMetadataSource interface {
	Fetch(ctx context.Context) ([]byte, error)
}

type ItemResolver struct {
	cachePath string
	source    ItemMetadataSource
	index     map[string]string
	display   map[string]string
}

type metadataItem struct {
	UniqueName     string            `json:"UniqueName"`
	LocalizedNames map[string]string `json:"LocalizedNames"`
}

func NewItemResolver(cachePath string, source ItemMetadataSource) *ItemResolver {
	return &ItemResolver{
		cachePath: cachePath,
		source:    source,
		index:     map[string]string{},
		display:   map[string]string{},
	}
}

func (r *ItemResolver) Load(ctx context.Context) error {
	slog.Info("item_resolver_load_started", "flow", "item_resolver", "cache_path", r.cachePath)
	data, err := os.ReadFile(r.cachePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.Error("item_resolver_cache_read_failed", "flow", "item_resolver", "cache_path", r.cachePath, "error", err)
			return err
		}
		slog.Info("item_resolver_cache_miss", "flow", "item_resolver", "cache_path", r.cachePath)
		data, err = r.source.Fetch(ctx)
		if err != nil {
			slog.Error("item_resolver_download_failed", "flow", "item_resolver", "error", err)
			return err
		}
		if err := os.MkdirAll(filepath.Dir(r.cachePath), 0o755); err != nil {
			slog.Error("item_resolver_cache_dir_failed", "flow", "item_resolver", "cache_path", r.cachePath, "error", err)
			return err
		}
		if err := os.WriteFile(r.cachePath, data, 0o644); err != nil {
			slog.Error("item_resolver_cache_write_failed", "flow", "item_resolver", "cache_path", r.cachePath, "error", err)
			return err
		}
		slog.Info("item_resolver_cache_written", "flow", "item_resolver", "cache_path", r.cachePath, "bytes", len(data))
	} else {
		slog.Info("item_resolver_cache_hit", "flow", "item_resolver", "cache_path", r.cachePath, "bytes", len(data))
	}

	if err := r.loadData(data); err != nil {
		slog.Error("item_resolver_index_failed", "flow", "item_resolver", "error", err)
		return err
	}
	slog.Info("item_resolver_loaded", "flow", "item_resolver", "indexed_names", len(r.index))
	return nil
}

func (r *ItemResolver) Resolve(name string) (string, bool) {
	normalized := Normalize(name)
	item, ok := r.index[normalized]
	slog.Info("item_resolver_resolve", "flow", "item_resolver", "input", name, "normalized", normalized, "found", ok, "base_id", item)
	return item, ok
}

func (r *ItemResolver) Suggest(name string, limit int) []string {
	normalized := Normalize(name)
	type candidate struct {
		name     string
		distance int
	}
	seen := map[string]bool{}
	var candidates []candidate

	for normalizedName, displayName := range r.display {
		if seen[displayName] {
			continue
		}
		distance := levenshtein(normalized, normalizedName)
		if strings.Contains(normalizedName, normalized) || strings.Contains(normalized, normalizedName) {
			distance = 0
		}
		candidates = append(candidates, candidate{name: displayName, distance: distance})
		seen[displayName] = true
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].distance == candidates[j].distance {
			return candidates[i].name < candidates[j].name
		}
		return candidates[i].distance < candidates[j].distance
	})

	if limit > len(candidates) {
		limit = len(candidates)
	}
	out := make([]string, 0, limit)
	for _, candidate := range candidates[:limit] {
		out = append(out, candidate.name)
	}
	slog.Info("item_resolver_suggest", "flow", "item_resolver", "input", name, "suggestions", len(out))
	return out
}

func (r *ItemResolver) loadData(data []byte) error {
	var items []metadataItem
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}

	r.index = map[string]string{}
	r.display = map[string]string{}
	for _, item := range items {
		base := baseItemID(item.UniqueName)
		if base == "" {
			continue
		}
		for _, name := range item.LocalizedNames {
			r.addName(name, base, name)
			for _, alias := range itemAliases(name) {
				r.addName(alias, base, name)
			}
		}
	}
	return nil
}

func (r *ItemResolver) addName(name string, base string, display string) {
	normalized := Normalize(name)
	if normalized == "" {
		return
	}
	if existing, exists := r.index[normalized]; !exists || preferItemID(base, existing) {
		r.index[normalized] = base
		r.display[normalized] = display
	}
}

func itemAliases(name string) []string {
	normalized := Normalize(name)
	aliases := map[string]bool{}
	add := func(value string) {
		value = Normalize(value)
		if value != "" && value != normalized {
			aliases[value] = true
		}
	}

	short := stripLocalizedTier(normalized)
	add(short)
	if strings.HasPrefix(short, "sapatos ") {
		bootAlias := "botas " + strings.TrimPrefix(short, "sapatos ")
		add(bootAlias)
		add(strings.Replace(bootAlias, " de ", " do ", 1))
	}

	out := make([]string, 0, len(aliases))
	for alias := range aliases {
		out = append(out, alias)
	}
	return out
}

func stripLocalizedTier(normalized string) string {
	suffixes := []string{
		" do adepto",
		" do perito",
		" do mestre",
		" do grao-mestre",
		" do anciao",
		" do ancião",
	}
	for _, suffix := range suffixes {
		if strings.HasSuffix(normalized, Normalize(suffix)) {
			return strings.TrimSpace(strings.TrimSuffix(normalized, Normalize(suffix)))
		}
	}

	prefixes := []string{
		"adept's ",
		"expert's ",
		"master's ",
		"grandmaster's ",
		"elder's ",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(normalized, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(normalized, prefix))
		}
	}
	return normalized
}

func preferItemID(candidate string, existing string) bool {
	return itemPriority(candidate) < itemPriority(existing)
}

func itemPriority(itemID string) int {
	if strings.HasPrefix(itemID, "UNIQUE_") || strings.Contains(itemID, "VANITY") {
		return 10
	}
	return 0
}

func baseItemID(uniqueName string) string {
	parts := strings.SplitN(uniqueName, "_", 2)
	if len(parts) != 2 || len(parts[0]) < 2 || parts[0][0] != 'T' {
		return strings.SplitN(uniqueName, "@", 2)[0]
	}
	return strings.SplitN(parts[1], "@", 2)[0]
}
