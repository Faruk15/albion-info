# Albion Market Discord Bot Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a complete Go Discord bot that answers `!market` queries for Albion Online Data Project prices on the Americas/West server.

**Architecture:** The project uses small internal Go packages for config, parsing, resolving, API access, caching, market orchestration, formatting, and Discord handling. External services are behind interfaces so package tests use fixtures, mocks, and `httptest` instead of network calls.

**Tech Stack:** Go, standard library, `github.com/bwmarrin/discordgo`, table-driven tests, `httptest`, in-memory TTL cache, local JSON metadata cache.

---

## Constraints

- Work in the current repository root.
- Do not run any `kubectl` command directly or indirectly.
- Git commits are skipped because `.git` exists but is empty and the workspace is not a valid Git repository.
- Follow TDD: write failing tests, verify failure, implement, verify pass.

## File Map

- Create `go.mod`: module and `discordgo` dependency.
- Create `cmd/bot/main.go`: application entrypoint.
- Create `internal/config/config.go` and `config_test.go`: auth env loading and built-in operational defaults.
- Create `internal/cache/memory.go` and `memory_test.go`: generic TTL cache.
- Create `internal/resolver/normalizer.go`, `city_resolver.go`, `item_resolver.go`, and `resolver_test.go`: text normalization, city aliases, item metadata loading, item suggestions.
- Create `internal/parser/parser.go` and `parser_test.go`: `!market` parser.
- Create `internal/albionapi/models.go`, `client.go`, and `client_test.go`: Albion API client and models.
- Create `internal/market/service.go`, `formatter.go`, `service_test.go`, and `formatter_test.go`: orchestration, trend logic, Discord table formatting.
- Create `internal/bot/handler.go`, `discord.go`, and `handler_test.go`: Discord message handling and session wrapper.
- Create `.env.example`, `.gitignore`, `README.md`, `docs/architecture.md`, `docs/commands.md`, `docs/api.md`, and `docs/testing.md`.

## Task 1: Module, Config, And Project Scaffolding

**Files:**
- Create: `go.mod`
- Create: `.env.example`
- Create: `.gitignore`
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`

- [ ] **Step 1: Write failing config tests**

Test cases:

```go
func TestLoadRequiresDiscordToken(t *testing.T) {}
func TestLoadReadsAuthenticationEnvironment(t *testing.T) {}
func TestDefaultsAreBuiltInNotEnvironmentDriven(t *testing.T) {}
```

Expected config API:

```go
type Config struct {
    DiscordToken         string
    DiscordApplicationID string
    AlbionAPIBaseURL     string
    CommandPrefix        string
    HTTPTimeout          time.Duration
    CurrentCacheTTL      time.Duration
    HistoryCacheTTL      time.Duration
    ItemsMetadataURL     string
    ItemsCachePath       string
}

func Load() (Config, error)
```

- [ ] **Step 2: Run config tests and verify RED**

Run: `go test ./internal/config`

Expected: FAIL because package/functions do not exist yet.

- [ ] **Step 3: Implement minimal module and config**

Create `go.mod`, `.env.example`, `.gitignore`, and config constants. `.env.example` contains only `DISCORD_TOKEN=` and `DISCORD_APPLICATION_ID=`.

- [ ] **Step 4: Run config tests and verify GREEN**

Run: `go test ./internal/config`

Expected: PASS.

## Task 2: In-Memory TTL Cache

**Files:**
- Create: `internal/cache/memory.go`
- Test: `internal/cache/memory_test.go`

- [ ] **Step 1: Write failing cache tests**

Test cases:

```go
func TestMemoryCacheReturnsStoredValueBeforeExpiry(t *testing.T) {}
func TestMemoryCacheExpiresValues(t *testing.T) {}
func TestMemoryCacheOverwriteRefreshesValue(t *testing.T) {}
```

Expected API:

```go
type Memory[T any] struct {}
func NewMemory[T any](ttl time.Duration) *Memory[T]
func (m *Memory[T]) Set(key string, value T)
func (m *Memory[T]) Get(key string) (T, bool)
```

- [ ] **Step 2: Run cache tests and verify RED**

Run: `go test ./internal/cache`

Expected: FAIL because package does not exist.

- [ ] **Step 3: Implement minimal cache**

Use `sync.RWMutex`, `time.Now`, and per-entry expiry.

- [ ] **Step 4: Run cache tests and verify GREEN**

Run: `go test ./internal/cache`

Expected: PASS.

## Task 3: Resolver Normalization And Cities

**Files:**
- Create: `internal/resolver/normalizer.go`
- Create: `internal/resolver/city_resolver.go`
- Test: `internal/resolver/resolver_test.go`

- [ ] **Step 1: Write failing normalizer and city tests**

Test cases:

```go
func TestNormalizeLowercasesTrimsCollapsesSpacesAndRemovesAccents(t *testing.T) {}
func TestCityResolverRecognizesAliases(t *testing.T) {}
func TestCityResolverSuggestsTypo(t *testing.T) {}
func TestCityResolverReturnsOptionsForInvalidCity(t *testing.T) {}
```

Expected city API:

```go
type CityResolver struct {}
func NewCityResolver() CityResolver
func (r CityResolver) Resolve(input string) (string, bool)
func (r CityResolver) Suggest(input string) []string
func (r CityResolver) Options() []string
```

- [ ] **Step 2: Run resolver tests and verify RED**

Run: `go test ./internal/resolver`

Expected: FAIL because resolver code does not exist.

- [ ] **Step 3: Implement normalizer and city resolver**

Use standard library Unicode decomposition helpers where possible and an explicit fallback map for common Portuguese accents.

- [ ] **Step 4: Run resolver tests and verify GREEN**

Run: `go test ./internal/resolver`

Expected: PASS.

## Task 4: Command Parser

**Files:**
- Create: `internal/parser/parser.go`
- Test: `internal/parser/parser_test.go`

- [ ] **Step 1: Write failing parser tests**

Test cases:

```go
func TestParseMarketCommandExamples(t *testing.T) {}
func TestParseMarketHelp(t *testing.T) {}
func TestParseRejectsInvalidTier(t *testing.T) {}
func TestParseRejectsInvalidEnchantment(t *testing.T) {}
func TestParseRejectsInvalidCity(t *testing.T) {}
func TestParseRejectsEmptyItem(t *testing.T) {}
```

Expected parser API:

```go
type Query struct {
    Help        bool
    ItemName    string
    Tier        int
    Enchantment int
    City        string
}

func Parse(input string, cities interface{ Resolve(string) (string, bool) }) (Query, error)
```

- [ ] **Step 2: Run parser tests and verify RED**

Run: `go test ./internal/parser`

Expected: FAIL because parser code does not exist.

- [ ] **Step 3: Implement parser**

Detect `!market`, `help`, trailing city aliases, trailing tier/enchantment, and item name. Return typed errors for invalid item, tier, enchantment, and city.

- [ ] **Step 4: Run parser tests and verify GREEN**

Run: `go test ./internal/parser`

Expected: PASS.

## Task 5: Item Resolver

**Files:**
- Modify: `internal/resolver/item_resolver.go`
- Test: `internal/resolver/resolver_test.go`

- [ ] **Step 1: Write failing item resolver tests**

Test cases:

```go
func TestItemResolverFindsLocalizedName(t *testing.T) {}
func TestItemResolverNormalizesAccentedInput(t *testing.T) {}
func TestItemResolverReturnsSuggestionsForMissingItem(t *testing.T) {}
func TestItemResolverLoadsFromCacheBeforeDownloading(t *testing.T) {}
```

Expected API:

```go
type ItemResolver struct {}
type ItemMetadataSource interface { Fetch(ctx context.Context) ([]byte, error) }
func NewItemResolver(cachePath string, source ItemMetadataSource) *ItemResolver
func (r *ItemResolver) Load(ctx context.Context) error
func (r *ItemResolver) Resolve(name string) (string, bool)
func (r *ItemResolver) Suggest(name string, limit int) []string
```

- [ ] **Step 2: Run resolver tests and verify RED**

Run: `go test ./internal/resolver`

Expected: FAIL because item resolver code does not exist.

- [ ] **Step 3: Implement item resolver**

Parse metadata fixtures shaped like Albion localized JSON. Build a normalized name index and write downloaded metadata to `data/items.json`.

- [ ] **Step 4: Run resolver tests and verify GREEN**

Run: `go test ./internal/resolver`

Expected: PASS.

## Task 6: Albion API Client

**Files:**
- Create: `internal/albionapi/models.go`
- Create: `internal/albionapi/client.go`
- Test: `internal/albionapi/client_test.go`

- [ ] **Step 1: Write failing API client tests**

Test cases:

```go
func TestClientCurrentPricesSuccess(t *testing.T) {}
func TestClientHistorySuccess(t *testing.T) {}
func TestClientReturnsErrorForEmptyResponse(t *testing.T) {}
func TestClientReturnsErrorForHTTP500(t *testing.T) {}
func TestClientReturnsErrorForInvalidJSON(t *testing.T) {}
func TestClientHonorsTimeout(t *testing.T) {}
```

Expected API:

```go
type Client struct {}
func NewClient(baseURL string, timeout time.Duration) *Client
func (c *Client) CurrentPrices(ctx context.Context, itemID string, locations []string) ([]CurrentPrice, error)
func (c *Client) History(ctx context.Context, itemID string, location string, start, end time.Time) ([]HistoryEntry, error)
```

- [ ] **Step 2: Run API client tests and verify RED**

Run: `go test ./internal/albionapi`

Expected: FAIL because package does not exist.

- [ ] **Step 3: Implement API client**

Use `net/http`, context, URL escaping, `User-Agent`, status checks, JSON decoding, and typed structs.

- [ ] **Step 4: Run API client tests and verify GREEN**

Run: `go test ./internal/albionapi`

Expected: PASS.

## Task 7: Market Formatter

**Files:**
- Create: `internal/market/formatter.go`
- Test: `internal/market/formatter_test.go`

- [ ] **Step 1: Write failing formatter tests**

Test cases:

```go
func TestFormatCurrentPricesTable(t *testing.T) {}
func TestFormatCityHistoryTable(t *testing.T) {}
func TestFormatterKeepsMessagesWithinDiscordLimit(t *testing.T) {}
```

Expected API:

```go
type Formatter struct {}
func NewFormatter() Formatter
func (f Formatter) CurrentPrices(item string, tier int, enchantment int, rows []CurrentPriceRow) []string
func (f Formatter) CityHistory(item string, tier int, enchantment int, city string, row HistoryRow) []string
```

- [ ] **Step 2: Run formatter tests and verify RED**

Run: `go test ./internal/market`

Expected: FAIL because package does not exist.

- [ ] **Step 3: Implement formatter**

Format Markdown code blocks, Brazilian-style thousands separators with dots, compact dates, and split output if needed.

- [ ] **Step 4: Run formatter tests and verify GREEN**

Run: `go test ./internal/market`

Expected: PASS.

## Task 8: Market Service

**Files:**
- Create: `internal/market/service.go`
- Test: `internal/market/service_test.go`

- [ ] **Step 1: Write failing service tests**

Test cases:

```go
func TestServiceCurrentPricesAllCities(t *testing.T) {}
func TestServiceCityHistoryIncludesTrend(t *testing.T) {}
func TestServiceMissingDataReturnsFriendlyMessage(t *testing.T) {}
func TestTrendHighLowAndUndefined(t *testing.T) {}
```

Expected API:

```go
type Service struct {}
func NewService(parser Parser, items ItemResolver, cities CityResolver, api AlbionAPI, formatter Formatter) *Service
func (s *Service) Handle(ctx context.Context, message string) ([]string, error)
```

- [ ] **Step 2: Run service tests and verify RED**

Run: `go test ./internal/market`

Expected: FAIL because service code does not exist.

- [ ] **Step 3: Implement service**

Resolve command, build item IDs, call API, choose history buckets nearest 7/15/30 days, calculate trend, and return formatted messages.

- [ ] **Step 4: Run service tests and verify GREEN**

Run: `go test ./internal/market`

Expected: PASS.

## Task 9: Discord Bot Layer And Main

**Files:**
- Create: `internal/bot/handler.go`
- Create: `internal/bot/discord.go`
- Test: `internal/bot/handler_test.go`
- Create: `cmd/bot/main.go`

- [ ] **Step 1: Write failing bot handler tests**

Test cases:

```go
func TestHandlerIgnoresBotMessages(t *testing.T) {}
func TestHandlerIgnoresNonMarketMessages(t *testing.T) {}
func TestHandlerSendsServiceResponses(t *testing.T) {}
func TestHandlerSendsFriendlyError(t *testing.T) {}
```

Expected handler API:

```go
type MarketService interface { Handle(context.Context, string) ([]string, error) }
type Messenger interface { Send(channelID string, content string) error }
type Handler struct {}
func NewHandler(service MarketService, messenger Messenger) *Handler
func (h *Handler) HandleMessage(ctx context.Context, authorBot bool, channelID string, content string) error
```

- [ ] **Step 2: Run bot tests and verify RED**

Run: `go test ./internal/bot`

Expected: FAIL because package does not exist.

- [ ] **Step 3: Implement bot handler, Discord adapter, and main**

Use `discordgo`, message content intent, auth token from config, resolver loading, API client, service wiring, and graceful process wait.

- [ ] **Step 4: Run bot tests and verify GREEN**

Run: `go test ./internal/bot`

Expected: PASS.

## Task 10: Documentation And Full Verification

**Files:**
- Create: `README.md`
- Create: `docs/architecture.md`
- Create: `docs/commands.md`
- Create: `docs/api.md`
- Create: `docs/testing.md`

- [ ] **Step 1: Write documentation**

Cover setup, Discord Developer Portal message content intent, env auth, local run, tests, commands, cities, API endpoints, enchantment versus quality, and data freshness caveats.

- [ ] **Step 2: Format code**

Run: `gofmt -w cmd internal`

Expected: command exits 0.

- [ ] **Step 3: Run all tests**

Run: `go test ./...`

Expected: PASS.

- [ ] **Step 4: Run vet**

Run: `go vet ./...`

Expected: PASS.

## Self Review

- Spec coverage: parser, resolver, API client, cache, market service, Discord layer, docs, and acceptance tests all have tasks.
- Placeholder scan: no `TBD`, `TODO`, or unspecified implementation slots.
- Type consistency: package-level APIs are defined before use and refined by tests during execution.
