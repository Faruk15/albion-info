package resolver

import (
	"log/slog"
	"sort"
)

type CityResolver struct {
	aliases map[string]string
	options []string
}

func NewCityResolver() CityResolver {
	options := []string{"Bridgewatch", "Caerleon", "Fort Sterling", "Lymhurst", "Martlock", "Thetford", "Brecilien", "Black Market"}
	aliases := map[string]string{}

	add := func(city string, values ...string) {
		aliases[Normalize(city)] = city
		for _, value := range values {
			aliases[Normalize(value)] = city
		}
	}

	add("Bridgewatch", "bridge", "bw")
	add("Caerleon", "caer")
	add("Fort Sterling", "fortsterling", "fs")
	add("Lymhurst", "lym")
	add("Martlock", "mart")
	add("Thetford", "thet")
	add("Brecilien", "brec")
	add("Black Market", "blackmarket", "bm")

	return CityResolver{aliases: aliases, options: options}
}

func (r CityResolver) Resolve(input string) (string, bool) {
	normalized := Normalize(input)
	city, ok := r.aliases[normalized]
	slog.Info("city_resolver_resolve", "flow", "city_resolver", "input", input, "normalized", normalized, "found", ok, "city", city)
	return city, ok
}

func (r CityResolver) Suggest(input string) []string {
	normalized := Normalize(input)
	type candidate struct {
		city     string
		distance int
	}
	seen := map[string]bool{}
	var candidates []candidate

	for alias, city := range r.aliases {
		if seen[city] {
			continue
		}
		distance := levenshtein(normalized, alias)
		if distance <= 4 {
			candidates = append(candidates, candidate{city: city, distance: distance})
			seen[city] = true
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].distance == candidates[j].distance {
			return candidates[i].city < candidates[j].city
		}
		return candidates[i].distance < candidates[j].distance
	})

	out := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		out = append(out, candidate.city)
	}
	slog.Info("city_resolver_suggest", "flow", "city_resolver", "input", input, "suggestions", len(out))
	return out
}

func (r CityResolver) Options() []string {
	out := make([]string, len(r.options))
	copy(out, r.options)
	return out
}

func levenshtein(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	dp := make([][]int, len(ar)+1)
	for i := range dp {
		dp[i] = make([]int, len(br)+1)
		dp[i][0] = i
	}
	for j := range dp[0] {
		dp[0][j] = j
	}
	for i := 1; i <= len(ar); i++ {
		for j := 1; j <= len(br); j++ {
			cost := 0
			if ar[i-1] != br[j-1] {
				cost = 1
			}
			dp[i][j] = minInt(
				dp[i-1][j]+1,
				dp[i][j-1]+1,
				dp[i-1][j-1]+cost,
			)
		}
	}
	return dp[len(ar)][len(br)]
}

func minInt(values ...int) int {
	min := values[0]
	for _, value := range values[1:] {
		if value < min {
			min = value
		}
	}
	return min
}
