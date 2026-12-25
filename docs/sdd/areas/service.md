# Service and domain (current)

Hexagonal layout. Adapters on the outside, domain in the middle. **Interface per consumer** — the package that *calls* a dependency owns that interface. Tests mock that package’s interfaces, never a sibling layer’s.

The **service** layer depends on **domain + its own interfaces**, never on `ports`, Telegram types, HTTP types, or SQL types. Postgres implements the repo ports and is what `cmd/bot` and `cmd/web` open. Redis implements `ports.Cache` and is what `cmd/bot` opens for FSM and what `cmd/web` opens for FX and HTTP idempotency. `memorycache` is unit tests only. Chat and HTTP are two clients of the same use cases. Chat stays on `telegram.Service`. HTTP stays on `httpapi.Service`. Neither client calls the other.

Payment ports belong to `4.6`–`4.7`. Do not add them now.

```text
cmd/bot/main.go          # Telegram long poll
cmd/web/main.go          # Mini App JSON HTTP; does not poll Telegram
internal/
  domain/            User, Bank, Automation, Money, Operation, errors, entitlement
  service/           use cases + BankRepository, AutomationRepository, UserRepository, OperationRepository, Transactor, Clock
  ports/             Cache, Notifier (Cache also exists so memorycache does not import telegram)
  adapter/
    telegram/        handlers, inline keyboards, conversation FSM, per-user pending FIFO; owns HTTPClient
    httpapi/         JSON HTTP for `cmd/web`; owns Service, Cache, Clock, Notifier
    postgres/        runtime repos for `cmd/bot` and `cmd/web` (satisfy service repo interfaces)
    rediscache/      runtime Cache for FSM, FX, and HTTP idempotency
    memorycache/     in-process Cache for unit tests; owns Clock
    clock/           real clock
  config/            env-based config
  text/              locale-keyed strings (`en`, `ru`, `uk`, `md`)
```

```mermaid
flowchart LR
  TG[Telegram] --> Pending[per-user FIFO]
  Pending --> Handlers
  Handlers --> Services
  Services --> Domain
  Services --> BankRepo
  Services --> AutoRepo
  Services --> UserRepo
  Services --> OpRepo
  Services --> Tx
  Services --> Clock
  BankRepo --> Postgres
  AutoRepo --> Postgres
  UserRepo --> Postgres
  OpRepo --> Postgres
  Tx --> Postgres
  Handlers --> Cache
  Cache --> Redis
  HTTP[HTTP /v1] --> HTTPHandlers[httpapi]
  HTTPHandlers --> Services
  HTTPHandlers --> Cache
```

## Driven dependencies (as code is now)

Owned by **service**:

- `BankRepository` — CRUD, list, balance upsert, and included totals grouped by currency; **all methods take `userID`**. No second repository for balances.
- `AutomationRepository` — create, reset, delete, get, get-by-name, and list; **all methods take `userID`**. No second repository for steps. Get and list return steps in `position` order. List is ordered by name, case-insensitive, then id.
- `UserRepository` — upsert on first seen, `Get` by Telegram id, update `LastActivityAt`, read and set `last_currency`. `Upsert` does not write `last_currency`. Unknown id is `ErrUserNotFound`.
- `OperationRepository` — append-only operations
- `Transactor` — `InTx` for create-bank, add/spend/set/delete/rename/transfer, automation create/reset/delete, and automation `Run`. Postgres retries up to 3 times on deadlock (`40P01`) and serialization (`40001`)
- `Clock` — `Now()` for activity and tests

Owned by **memorycache** (unit tests):

- `Clock` — `Now()` for TTL expiry

Owned by **telegram**:

- `HTTPClient` — `Do(*http.Request)` for Bot API transport. Production uses `net/http`; tests use mockery.
- `Cache` — conversation FSM. Telegram owns the interface; `ports.Cache` remains so adapters do not import telegram. Runtime is Redis; `memorycache` stays for TTL unit tests.

Owned by **httpapi**:

- `Service` — the Mini App use cases: profile, locale, banks, totals, add/spend/set, transfer/quote, automations, preview, and run. Same `service.Service` as chat.
- `Cache` — Redis idempotency store. `Get`, `Set`, and `SetNX`. Keys are `idempotency:{userID}:{key}`, not `fsm:`.
- `Clock` — `Now()` for initData `auth_date`.
- `Notifier` — `/v1/feedback` forwards to `ADMIN_TELEGRAM_ID` through the Bot API. Empty admin id makes feedback unavailable.

Still in **ports**:

- `Cache` — same interface, used by `rediscache` and `memorycache` without importing telegram
- `Notifier` — send a message to a Telegram user (handlers; `/feedback` forward; inactivity job in `4.4`)

## Write path

Add/spend/set/delete/rename/transfer run in one `Transactor` transaction (balance change + operation row). `meta` snapshots the bank name as typed so `/history` still has a name after `ON DELETE SET NULL`.

Lock the bank row or rows first (`FOR UPDATE`, ascending id when two banks are locked), then read and write `bank_balances` in that transaction. A missing balance is inserted inside that transaction. The primary key is the guard. The service parses the code again with `ParseCurrency`. Handlers do not pass raw text through.

`CreateBank` takes the validated code. It does not read `DEFAULT_CURRENCY`. One transaction inserts the bank, one balance at `0` in that code, and sets `users.last_currency`.

`Add` creates a missing balance at the amount, or adds to the existing row. A negative amount is rejected; zero is allowed. `Set` creates a missing balance at the amount, or replaces the row, including a negative or zero amount. `Spend` of a missing currency returns `ErrCurrencyNotInBank` and inserts nothing. Spend of an existing row may go negative. A negative spend amount is rejected; zero is allowed. Add, spend, and set set `last_currency` to the code they applied.

`Delete` removes the bank. Cascade removes its balances. One `delete` operation: `currency` NULL, `amount_cents` 0, `balance_after_cents` NULL, `meta` the bank name. `Rename` does not move money. A new rename row has `currency` NULL, `amount_cents` 0, `balance_after_cents` NULL, and `meta` `Old -> New`.

`CreateAutomation` trims the name, rejects empty, duplicate (case-insensitive), zero steps, unknown kind, negative amount, invalid currency, or a `bank_id` that is not this user's, and writes nothing. It parses each currency again with `ParseCurrency`, assigns 1-based positions from definition order, locks the named banks by ascending id, and inserts the automation plus steps in one transaction. `fill` is accepted; the cap is `amount_cents` and zero is allowed. `ResetAutomation` keeps the name and replaces every step with the same validation. `DeleteAutomation` removes the automation and its steps; banks and balances stay. Unknown automation → `ErrAutomationNotFound`. Create, reset, and delete do not write an `operations` row and do not change `bank_balances`.

`Run` reloads the automation and its steps, locks every named bank `FOR UPDATE` by ascending id, and applies add, spend, and fill in `position` order in one transaction. Add matches `/add`, including creating a missing currency. Spend matches `/spend`: a missing currency is `ErrCurrencyNotInBank` and the whole run writes nothing. A missing bank writes nothing. A fill converts every balance on that bank into the step currency with `RateProvider.Quote` and `domain.ConvertCents`, sums those cents, and adds only the shortfall in the step currency. Already at or above the cap → add nothing and write no `operations` row. Below the cap → create a missing step currency when needed and write one `add` for the amount actually added. A later step on the same bank sees the balances after this fill. `ErrRateUnavailable` writes nothing. Each applied add or spend writes the same `operations` row `/add` or `/spend` would write. `last_currency` becomes the code of the last applied step. `Run` returns the automation plus each step's bank name, before, and after. `PreviewFill` returns the live step-currency balance and the shortfall for the confirm card and does not write. Handlers do not apply steps one by one. Yes recomputes quotes inside the transaction.

`Transfer` takes a source currency and a destination currency. The same code does not call `Quote`. `ErrSameBank` when that code is also the same bank. `ErrCurrencyNotInBank` when the source row is missing. A missing destination row is inserted, then credited by the same cents. Different codes call `RateProvider.Quote` inside the transaction, including when both bank ids match. One bank locks that row; two banks lock by ascending id. Convert with `domain.ConvertCents` (half away from zero, no `float64`). A zero result is `ErrConvertedAmountZero`. A dest amount that no longer matches the confirmed cents returns `QuoteMovedError` and writes nothing. `ErrRateUnavailable` writes nothing. Otherwise debit the source cents and credit the converted cents. One `operations` row on the source bank: `currency` is the source code, `amount_cents` the positive source amount, `balance_after_cents` the source balance after, `meta` the destination bank id (which may equal the source id). Same-currency rows leave `dest_currency`, `dest_amount_cents`, and `fx_rate` NULL. A converted row sets all three; `fx_rate` is the quote ratio as a decimal string. It sets `last_currency` to the source code. `ErrCurrencyMismatch` and `ChangeCurrency` are gone. Historical `currency` rows stay readable. Nothing writes new ones. `cmd/bot` and `cmd/web` wire `internal/adapter/fx` with the production Redis cache and `net/http`.

Do **not** store money as `float64`. Do not put Telegram `Update` types inside `service/`.

## Profile and access

`UpsertUser` is the activity write for a seen Telegram user. Chat middleware and HTTP auth both call it.

`Profile` loads the user with `UserRepository.Get` and returns locale, `last_currency`, plan, trial end, discount, and `Entitlement`. Unknown user is `ErrUserNotFound`. `Entitlement` still returns full access until `4.5`.

`requireFullAccess` is the single future gate. It loads the user, calls `Entitlement`, and returns `ErrAccessDenied` when access is not full. Today that never happens. `CreateBank`, `Delete`, `Toggle`, `Rename`, `UpdateBank`, `Transfer`, `CreateAutomation`, `ResetAutomation`, `DeleteAutomation`, and `Run` call it after input validation and before writes. `Add`, `Spend`, and `Set` do not. Handlers do not own a second copy of that rule. Domain errors stay comparable with `errors.Is` / typed errors (`QuoteMovedError`, `ErrAccessDenied`). Chat handlers keep calling `telegram.Service`. HTTP maps those errors to stable `code` values and does not return chat catalog text.

## HTTP client

`internal/adapter/httpapi` is the JSON adapter. Every `/v1` call sends raw Telegram `initData` as `Authorization: tma …`. The server checks HMAC with the bot token (`WebAppData`) and rejects stale `auth_date` (`WEBAPP_AUTH_TTL`, default `24h`). Missing or invalid auth is `401`. A bank or automation id from another user is not found.

Bodies use domain ids, currency codes, and integer cents. Mutating `POST` / `PATCH` / `DELETE` require `Idempotency-Key`. Replay of the same key, user, method, path, and body returns the first stored result (`WEBAPP_IDEMPOTENCY_TTL`, default `24h`) and does not apply money twice. The same key with a different request is `idempotency_key_conflict`. A key whose first write is still in flight is `idempotency_in_progress`. Quote and automation preview write nothing and do not require that header.

FX quote returns dest cents and the rate label. Confirm sends `confirmed_dest_cents`. A moved quote is `quote_moved` and writes nothing. `GET /` serves the Mini App shell. `GET /health` returns `200`.

The Mini App creates a bank with `POST /v1/banks` (`CreateBank`: name, include flag, currency; first balance `0`). Rename and toggle go through `PATCH /v1/banks/{id}` (`UpdateBank`: name and/or include flag in one transaction). Delete is `DELETE /v1/banks/{id}` after confirm. A taken name is `bank_name_taken` and does not overwrite.

The Mini App adds, spends, and sets with `POST /v1/banks/{id}/add`, `/spend`, and `/set`. The body is a currency code and integer cents. The client parses a typed number into cents and rejects a currency token on the amount. Add and set may name a currency that is not yet on the bank. Spend of a missing currency is `currency_not_in_bank` and writes nothing. Negative add/spend cents are `invalid_amount`. Each submit sends a new `Idempotency-Key`. Replay of the same key returns the first result and does not apply money twice. These calls use the same `Add`, `Spend`, and `Set` use cases as chat.

The Mini App quotes with `POST /v1/transfers/quote` and writes with `POST /v1/transfers`. The body names both banks, both currency codes, and integer source cents. Same currency omits `confirmed_dest_cents` and writes immediately. Different currencies quote first, then confirm with `confirmed_dest_cents`. Quote writes nothing and does not require `Idempotency-Key`. A moved quote is `quote_moved` with the new dest cents and rate label, and writes nothing. Zero or negative transfer cents are `invalid_amount`. A converted amount that rounds to zero is `converted_amount_zero`. A missing rate is `rate_unavailable`. These calls use the same `Convert` and `Transfer` use cases as chat.

The Mini App lists automations with `GET /v1/automations` and opens one with `GET /v1/automations/{id}`. Create is `POST /v1/automations` with the name and steps. Reset is `POST /v1/automations/{id}/reset` with replacement steps; the name stays. Delete is `DELETE /v1/automations/{id}` after confirm; banks stay. Preview is `POST /v1/automations/{id}/preview` and writes nothing. Run is `POST /v1/automations/{id}/run` after Yes. Preview omits `Idempotency-Key`. Create, reset, delete, and run send a new `Idempotency-Key`. A taken name is `automation_name_taken`. Empty steps are `empty_automation_steps`. A missing bank on run is `bank_not_found`. A spend of a missing currency is `currency_not_in_bank`. A missing fill rate is `rate_unavailable`. Preview of a deleted step bank returns `missing_bank` and omits `shortfall_cents`. These calls use the same `CreateAutomation`, `ResetAutomation`, `DeleteAutomation`, `ListAutomations`, `GetAutomation`, `PreviewFill`, and `Run` use cases as chat.

## Domain sketches

```go
type UserID int64

type Money int64 // cents

type Balance struct {
    Currency string
    Amount   Money
}

type Bank struct {
    ID             int64
    UserID         UserID
    Name           string
    Balances       []Balance
    IncludeInTotal bool
    CreatedAt      time.Time
    UpdatedAt      time.Time
}

type User struct {
    TelegramID      UserID
    Username        string
    LastActivityAt  time.Time
    Plan            string // "trial" now; paid plans in 4.7
    TrialEndsAt     time.Time
    DiscountPercent *int // nil = not whitelisted; 100 = free; 50 = 50% off
    Locale          string // default "en"
    ReferredBy      *UserID // set once from /start payload
    LastCurrency    string  // default USD; Upsert does not write it
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

type Profile struct {
    Locale          string
    LastCurrency    string
    Plan            string
    TrialEndsAt     time.Time
    DiscountPercent *int
    Access          Access
}

type Automation struct {
    ID        int64
    UserID    UserID
    Name      string
    Steps     []AutomationStep
    CreatedAt time.Time
    UpdatedAt time.Time
}

type AutomationStep struct {
    Position    int
    Kind        string // add, spend, fill
    BankID      int64
    Currency    string
    AmountCents Money
}
```

`ParseCurrency` accepts `USDT` or an active ISO 4217 code from `golang.org/x/text/currency.ParseISO`. Input is trimmed and uppercased. Symbols, names, and other crypto are invalid.

`FormatMoney` keeps two decimal places and a `.` for every code. `USD` is `$10.00` / `-$10.00`. `EUR` is `€10.00` / `-€10.00`. Every other code is `10.00 UAH` / `10.00 USDT` / `-10.00 UAH`. `CurrencyUnit` is `$`, `€`, or the code, for amount prompts.

`CompareCurrency` ranks `USD`, `EUR`, `USDT`, then other codes A→Z. `SortBalances` and `Total` use that one rank. `Total` returns `[]CurrencyTotal`: one sum per included currency. A bank with two currencies contributes to two groups. A currency that sums to `0` still appears. `All` returns the bank list plus that set. An empty included set is `USD` and `0`. The service does not add those groups into one number.

Parse user amounts (`100`, `100.5`, `100.50`) into cents; reject more than 2 decimal places. A currency token (`$100`, `100 USD`) is an invalid amount.

## Layer rules

- Match clean Go: small files, no comments on obvious code, no one-use aliases
- **Interface per consumer:** define the smallest interface the caller needs in the caller’s package; generate mocks next to that package
- Service must not import `ports`, `database/sql`, Postgres, or Telegram packages
- Adapters depend inward (e.g. postgres compile-check against `service.BankRepository` and `service.AutomationRepository`)
- Repositories return domain types
- User-facing copy only in `internal/text`
- Reusable tokens live in `domain` as consts: `Yes` / `No`, and command names used in more than one place (`newbank`, `add`, `spend`, `set`, `delete`, `bank`, `banks`, `total`, `all`, `rename`, `transfer`). Operation type `currency` stays for historical rows. Nothing writes a new one. Handler-only names (`start`, `help`, `cancel`, `feedback`) stay in telegram.
- Do not extend tech debt: if a shortcut fights the architecture, fix the design
- Tests describe business rules, not line coverage
- Tests of layer X import `X/mocks`, never another layer’s mocks
- Unit tests use mockery for every mockable consumer interface. Custom doubles require a reason and user approval.
- Mocks live next to the consumer (`internal/service/mocks`, `internal/adapter/memorycache/mocks`, `internal/adapter/telegram/mocks`, `internal/adapter/httpapi/mocks`, `internal/ports/mocks`, …). Service tests must not import `ports/mocks`.
