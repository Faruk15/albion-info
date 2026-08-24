# Albion Market Discord Bot Design

## Context

Build a Go Discord bot for Albion Online market lookups on the Americas/West server. The bot listens for `!market`, resolves friendly item names to Albion item IDs, queries the Albion Online Data Project API, and returns compact Markdown tables.

The project will be created in the repository root. The item metadata resolver will download `items.json` automatically on first run and cache it locally under `data/items.json`.

## Goals

- Provide `!market help`.
- Parse item names with optional tier, enchantment, and city.
- Default to Tier 4 and enchantment 0 when omitted.
- Resolve supported city aliases to canonical Albion city names.
- Resolve item names through normalized metadata from `items.json`, including Portuguese names when metadata provides them.
- Query current prices for all supported cities when no city is supplied.
- Query current price plus 7, 15, and 30 day historical values when a city is supplied.
- Format Discord-safe responses under the 2000 character limit.
- Keep external dependencies behind interfaces so tests can use mocks and local fixtures.
- Document setup, commands, API usage, architecture, and testing.

## Non-Goals

- Slash commands are not part of this MVP.
- User-configurable language selection is not part of this MVP.
- Database persistence is not part of this MVP.
- Item fuzzy matching will be simple and local, capped at five suggestions.
- Quality filtering is not part of this MVP except using the API defaults or quality 1 when needed by implementation.

## Architecture

Use a modular package layout:

- `cmd/bot`: application entrypoint.
- `internal/config`: environment loading and defaults.
- `internal/bot`: Discord session setup and message handling.
- `internal/parser`: command parsing and validation of tier/enchantment syntax.
- `internal/resolver`: city aliases, text normalization, item metadata loading, item lookup, and suggestions.
- `internal/albionapi`: HTTP client for Albion Online Data endpoints.
- `internal/cache`: generic in-memory TTL cache.
- `internal/market`: orchestration service, item ID construction, trend calculation, and response formatting.

The Discord layer will be thin. It receives messages, ignores bot messages, checks the command prefix, and delegates to a handler/service. The market layer coordinates parsing, city/item resolution, API calls, and formatting.

## Configuration

Sensitive authentication values are configured through environment variables:

- `DISCORD_TOKEN`: required.
- `DISCORD_APPLICATION_ID`: optional for this message-command MVP.

Non-sensitive operational settings are constants/defaults in code:

- command prefix: `!market`
- HTTP timeout: 10 seconds
- current price cache TTL: 120 seconds
- history cache TTL: 3600 seconds
- Albion API base URL: `https://west.albion-online-data.com/api/v2`
- item metadata URL: the Albion Online Data Project item metadata URL used by the resolver
- item cache path: `data/items.json`

The Discord token will never be hardcoded. `.env.example` documents only authentication-related environment variables.

## Command Parsing

The parser accepts:

- `!market help`
- `!market <item name>`
- `!market <item name> <tier>`
- `!market <item name> <tier.enchantment>`
- `!market <item name> <tier.enchantment> <city alias>`

Parsing rules:

- The command must begin with the built-in prefix `!market`.
- Tier is an integer from 1 to 8.
- Enchantment is an integer from 0 to 4.
- `6.2` means Tier 6 with enchantment 2.
- Missing tier defaults to 4.
- Missing enchantment defaults to 0.
- City, if present, is parsed from the trailing token or trailing two-token phrase so aliases such as `black market` and `fort sterling` work.
- The remaining tokens form the item name.
- Empty item names are invalid.

The parser will return structured data plus typed errors. User-facing error text is produced by the market or bot layer so validation messages stay consistent.

## City Resolution

Supported canonical cities:

- `Bridgewatch`
- `Caerleon`
- `Fort Sterling`
- `Lymhurst`
- `Martlock`
- `Thetford`
- `Brecilien`
- `Black Market`

Supported aliases:

- `bridgewatch`, `bridge`, `bw`
- `caerleon`, `caer`
- `fort sterling`, `fortsterling`, `fs`
- `lymhurst`, `lym`
- `martlock`, `mart`
- `thetford`, `thet`
- `brecilien`, `brec`
- `black market`, `blackmarket`, `bm`

City input is normalized with lowercase, accent removal, duplicate-space collapse, and trimming. Invalid cities return a friendly error with examples and accepted cities. Simple typo suggestions use local edit distance; for example, `briedwatch` should suggest `Bridgewatch`.

## Item Resolution

`ItemResolver` loads item metadata from `data/items.json` when present. If absent, it downloads metadata from the built-in Albion Online Data Project metadata URL, writes it to `data/items.json`, and builds an in-memory index.

Names are normalized with:

- lowercase
- accent removal
- duplicate-space collapse
- trim

The index maps normalized localized names to base item unique names. It includes Portuguese names when available in metadata. Tests use fixtures and do not require network access.

When an item is not found, the bot returns a concise message asking the user to verify the name. If near matches are available, it includes up to five suggestions.

Final item ID construction:

- No enchantment: `T{tier}_{base_id}`
- With enchantment: `T{tier}_{base_id}@{enchantment}`

The implementation will not use `qualities` as enchantment.

## Albion API Client

Base URL defaults to `https://west.albion-online-data.com/api/v2`.

Endpoints:

- Current prices: `GET /stats/prices/{item_ids}.json?locations={locations}`
- History: `GET /stats/history/{item_ids}.json?date={date}&end_date={end_date}&locations={locations}&time-scale=24`

HTTP behavior:

- Configurable timeout.
- Custom `User-Agent`.
- Standard Go transport, including gzip support through the standard client behavior.
- Non-2xx status codes return typed errors.
- Invalid JSON and empty responses return typed errors.
- API methods are exposed through interfaces for tests.

Current price display uses `sell_price_min`. Historical display uses the closest available bucket average price for 7, 15, and 30 days ago.

## Cache

Use a small in-memory TTL cache:

- Current price TTL defaults to 120 seconds.
- Historical price TTL defaults to 3600 seconds.
- Item metadata is cached on disk and indexed in memory.

Cache keys include item ID and locations. History keys also include date range and scale.

## Response Formatting

Responses use Markdown code blocks for aligned tables.

Without a city filter:

```text
Item: Botas de Assassino | Tier: 6.2

Cidade          Sell Min      Atualizado
Bridgewatch     12.300        2026-06-26 10:35
Caerleon        13.100        2026-06-26 10:20
```

With a city filter:

```text
Item: Botas de Assassino | Tier: 6.2 | Cidade: Bridgewatch

Hoje       7d atras    15d atras   30d atras   Tendencia
12.300     11.800      10.500      9.700       Alta
```

ASCII labels are used in source fixtures and docs where practical. User messages may contain Portuguese item names as typed by the user.

Trend rules:

- Current price greater than 30-day price: `Alta`
- Current price less than 30-day price: `Queda`
- Equal or insufficient data: `Estavel/Indefinida`

If a response approaches Discord's 2000 character limit, formatter output will prefer compact rows. If still too large, the bot can split the table across multiple messages through the Discord handler.

## Error Handling

User-facing errors are short and actionable:

- Invalid city: explain the city is invalid, show examples, and list accepted cities.
- Invalid tier or enchantment: explain `tier` and `tier.enchantment`, then show examples.
- Item not found: ask the user to verify the item name and include suggestions when available.
- API unavailable or no data: explain that Albion Online Data Project may not have recent data for that item/city.
- Configuration error: identify the missing or invalid environment variable.

Internal errors are wrapped with context but secrets are never logged.

## Testing Strategy

Development will follow TDD by writing failing tests before implementation for each package.

Required test areas:

- Parser examples, invalid tier, invalid enchantment, invalid city, and empty item.
- City resolver aliases, typo suggestions, and invalid city option listing.
- Item resolver normalization, found item, missing item, and suggestions using local fixtures.
- Albion API client success, history success, empty response, HTTP 500, timeout, and invalid JSON using `httptest`.
- Market service all-city current price, city-specific historical response, missing data, and trends.
- Formatter tables and Discord length handling.
- Config defaults and environment overrides.
- Cache hit, miss, expiry, and overwrite behavior.

Acceptance command:

```sh
go test ./...
```

## Documentation

Create:

- `README.md`: overview, prerequisites, Discord Developer Portal setup, environment setup, local run, tests, examples, tier/enchantment, cities, and data freshness note.
- `docs/architecture.md`: package responsibilities and data flow.
- `docs/commands.md`: command syntax and examples.
- `docs/api.md`: Albion API endpoints, enchantment versus quality, and response fields.
- `docs/testing.md`: TDD strategy and how to add tests.

## Risks And Decisions

- The exact metadata URL and shape can change. The resolver will isolate metadata parsing and tests will use fixtures.
- Some Albion item names may not have Portuguese localized values. The resolver will index every localized field it finds and fail gracefully when a name is absent.
- The API may return missing or stale market data. Responses will describe missing data instead of treating it as a bot failure.
- Discord message commands require message content intent to be enabled in the Discord Developer Portal.

## Acceptance Criteria

- `go test ./...` passes.
- The bot starts with `DISCORD_TOKEN` from the environment.
- `!market help` works.
- Parser accepts the required examples.
- Current prices are returned by city when no city is supplied.
- City-specific lookups include current, 7-day, 15-day, and 30-day values.
- Invalid city, tier, enchantment, and empty item errors are friendly.
- README and `docs/` are populated.
- Code is split into small testable packages with interfaces for external dependencies.
- No token, secret, or credential is hardcoded.
