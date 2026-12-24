# Service and domain (current)

Hexagonal layout. Adapters on the outside, domain in the middle. **Interface per consumer** — the package that *calls* a dependency owns that interface. Tests mock that package’s interfaces, never a sibling layer’s.

The **service** layer depends on **domain + its own interfaces**, never on `ports`, Telegram types, or SQL types. Postgres implements the repo ports and is what `cmd/bot` opens. Redis implements `ports.Cache` and is what `cmd/bot` opens for FSM. `memorycache` is unit tests only.

Payment ports belong to `4.6`–`4.7`. Do not add them now.

```text
cmd/bot/main.go          # only binary until 4.21
internal/
  domain/            User, Bank, Automation, Money, Operation, errors, entitlement
  service/           use cases + BankRepository, AutomationRepository, UserRepository, OperationRepository, Transactor, Clock
  ports/             Cache, Notifier (Cache also exists so memorycache does not import telegram)
  adapter/
    telegram/        handlers, inline keyboards, conversation FSM, per-user pending FIFO; owns HTTPClient
    postgres/        runtime repos for `cmd/bot` (satisfy service repo interfaces)
    rediscache/      runtime Cache for `cmd/bot` (FSM session store)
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

`Transfer` takes a source currency and a destination currency. The same code does not call `Quote`. `ErrSameBank` when that code is also the same bank. `ErrCurrencyNotInBank` when the source row is missing. A missing destination row is inserted, then credited by the same cents. Different codes call `RateProvider.Quote` inside the transaction, including when both bank ids match. One bank locks that row; two banks lock by ascending id. Convert with `domain.ConvertCents` (half away from zero, no `float64`). A zero result is `ErrConvertedAmountZero`. A dest amount that no longer matches the confirmed cents returns `QuoteMovedError` and writes nothing. `ErrRateUnavailable` writes nothing. Otherwise debit the source cents and credit the converted cents. One `operations` row on the source bank: `currency` is the source code, `amount_cents` the positive source amount, `balance_after_cents` the source balance after, `meta` the destination bank id (which may equal the source id). Same-currency rows leave `dest_currency`, `dest_amount_cents`, and `fx_rate` NULL. A converted row sets all three; `fx_rate` is the quote ratio as a decimal string. It sets `last_currency` to the source code. `ErrCurrencyMismatch` and `ChangeCurrency` are gone. Historical `currency` rows stay readable. Nothing writes new ones. `cmd/bot` wires `internal/adapter/fx` with the production Redis cache and `net/http`.

Do **not** store money as `float64`. Do not put Telegram `Update` types inside `service/`.

## Profile and access

`UpsertUser` is the activity write for a seen Telegram user. Every client entry path must call it: chat middleware today, HTTP in `4.23.3`.

`Profile` loads the user with `UserRepository.Get` and returns locale, `last_currency`, plan, trial end, discount, and `Entitlement`. Unknown user is `ErrUserNotFound`. `Entitlement` still returns full access until `4.5`.

`requireFullAccess` is the single future gate. It loads the user, calls `Entitlement`, and returns `ErrAccessDenied` when access is not full. Today that never happens. `CreateBank`, `Delete`, `Toggle`, `Rename`, `Transfer`, `CreateAutomation`, `ResetAutomation`, `DeleteAutomation`, and `Run` call it after input validation and before writes. `Add`, `Spend`, and `Set` do not. Handlers do not own a second copy of that rule. Domain errors stay comparable with `errors.Is` / typed errors (`QuoteMovedError`, `ErrAccessDenied`). Chat handlers keep calling `telegram.Service`.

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
- Mocks live next to the consumer (`internal/service/mocks`, `internal/adapter/memorycache/mocks`, `internal/adapter/telegram/mocks`, `internal/ports/mocks`, …). Service tests must not import `ports/mocks`.
