# Product requirements

Locked rules and the product roadmap. Current technical state lives in `docs/sdd/areas/`. Upcoming work lives in `docs/sdd/steps/`.

Do not reopen locked decisions unless the user changes them. Log changes in `docs/sdd/legacy/decisions-log.md` (historical; do not read that directory to implement a step).

## Vision

Telegram bot that lets a user split money into named **banks** (Travelling, Gifts, Live, Unplanned, …), change balances, and see totals. Some banks count toward the global total; some do not.

**Stages 0–3 (done):** clean Go, per-user SQLite, full bank CRUD/ops via Telegram, then a hardened private MVP (lint, persistence, docs, feedback, chat hygiene, write-path foundations, per-user command queue, sparse emojis, `/rename`, same-currency `/transfer`). Everyone still has **full banks**. No paywall.

**Stage 4 (public product):** Postgres, Redis, hosting, Telegram Mini App (`4.23`, next), trial → limited free tier, payments, Telegram admin, history/tips, i18n, multi-currency, growth programs, automations, dashboards, landing + web admin + channel, then a modular monolith (`cmd/bot`, `cmd/worker`, `cmd/web`). `4.23` already introduces `cmd/web` for the Mini App; `4.21` later extracts `cmd/worker`. Extract network microservices only if load or team size requires it.

Step numbering: `2.x` is the Telegram MVP stage. Product “stage 2” is `4.x`.

## Stage 3 vs Stage 4 (placement)

- **Stage 3:** private-use bot still has **full banks**. No paywall. Add UX polish plus schema/ports that are painful to retrofit (especially an operations log).
- **Stage 4, with a Stage 3 stub:** product feature later; Stage 3 only stores the field / writes the row / keeps a no-op checker.
- **Stage 4 only:** needs billing, a public site, or a second surface (web admin, dashboards, channel).
- **Do not split into microservices in Stage 3 or early Stage 4.** Hexagonal packages already are the seam. Last Stage 4 step is a **modular monolith** (extra `cmd/` binaries). Real service extraction is optional after load/team pain.

```mermaid
flowchart TB
  subgraph stage3 [Stage 3 hardened private MVP]
    lint[3.1-3.3 quality]
    fb[3.4 feedback forward]
    hygiene[3.5 edit or delete bot prompts]
    hooks[3.6 write-path foundations]
    queue[3.7-3.8 per-user command queue]
    emoji[3.9 outcome emojis]
    rename[3.10 rename bank]
    xfer[3.11 same-currency transfer]
  end
  subgraph stage4infra [Stage 4 infra and money]
    pg[4.1.x-4.3 Postgres Redis hosting]
    retain[4.4 inactivity paid kept longer]
    free[4.5 trial then limited free tier]
    pay[4.6-4.7 payments]
    adm[4.8 Telegram admin]
  end
  subgraph stage4product [Stage 4 product]
    hist[4.10-4.11 history and tips]
    i18n[4.12 language]
    fx[4.13-4.14 multi-currency and FX transfer]
    growth[4.15-4.16 referral and contributors]
    auto[4.22 automations]
    mini[4.23 Mini App]
    ops[4.17 dashboards]
    web[4.18-4.20 landing web admin channel]
    split[4.21 modular binaries]
  end
  stage3 --> stage4infra --> stage4product
```

| Idea | Stage 3 (now) | Stage 4 |
| --- | --- | --- |
| Feedback | `/feedback` forwards to `ADMIN_TELEGRAM_ID` via existing `Notifier`. No inbox table. | Persist feedback; admin inbox (Telegram first, web when `4.19` exists). |
| Chat flooding | Wizard prompts edited in place or deleted; typed answers in a flow deleted. Slash commands and outcomes stay. See [`areas/telegram.md`](areas/telegram.md). | Only if hygiene needs a second pass. |
| Command order | Per-user FIFO pending queue in the telegram adapter. Collapse only the obvious burst no-ops. See [`areas/telegram.md`](areas/telegram.md). | Multi-replica locking if `4.9` ever runs more than one bot process. |
| Emojis | Sparse office/finance emojis in `internal/text`. See [`areas/telegram.md`](areas/telegram.md). | Other language catalogs in `4.12` reuse the same emojis. |
| Rename bank | `/rename` pick → new name. Recase of the same bank is allowed. Writes an `operations` row. | Limited free tier must not rename the reserved `Total` bank (`4.5`). |
| Transaction history | Append-only `operations` on add/spend/set/delete/rename/transfer. **No `/history`.** | `/history` (pagination/filters). |
| Finance tips | Nothing (needs history UX + enough data). | Rule-based tips from operations. LLM optional later, not required. |
| Language | `users.locale` default `en`; `internal/text` locale-keyed with **only English**. No `/language`. | `/language` with a short list (languages chosen at that step). |
| Currencies | `banks.currency` + `DEFAULT_CURRENCY`. UX still one currency; totals still sum. | One balance per currency inside a bank (`4.14.2`). Codes are ISO 4217 or `USDT`. `$` and `€` only for USD and EUR. Totals grouped, never converted. `/currency` from `4.13.3` is retired in `4.14.2`. |
| Internal transfers | `/transfer` same currency, two-leg + one operation. | Same currency writes immediately and can open the destination balance (`4.14.2`). Different currencies, including two currencies in one bank, confirm a cached public FX quote (`4.14.1`, `4.14.3`). No hardcoded rate table. |
| Automations | Nothing. Repeat salary-style moves one command at a time. | Named recipes (`4.22`): create / reset / delete / list, then run add, spend, or fill-to-cap after Yes. Not a schedule. |
| Mini App | Chat is the only ledger UI. | Telegram Mini App (`4.23`) is the daily UI. Chat stays a full client. Both call the same service. `cmd/web` serves HTTPS. |
| Free tier | `Entitlement` helper always **full**. | After trial: unpaid = one bank named `Total` (several currencies allowed), only `/add` `/spend` `/set` (+ help/start/feedback/cancel). `/newbank`, automation commands, etc. promote paid. Trial / paid / 100% whitelist stay full. |
| Paid inactivity | Nothing extra (`Plan` / `LastActivityAt` already exist). | Amend `4.4`: paid and 100% whitelist kept longer (or exempt). Free/trial use the short window. Exact TTLs at that step. |
| Referral | Parse `/start <payload>` on **first** upsert; store `referred_by`. No rewards. | Codes, rewards (extra trial / discount) after billing. |
| Admin panel | `ADMIN_TELEGRAM_ID` (feedback + future admin). No panel. | `4.8` stays Telegram admin (whitelist, inspect). `4.19` web admin (feedback inbox, users, later dashboards). |
| Dashboards | Consistent `slog` fields (`user_id`, command). No metrics stack. | Usage, Bot API, payments. Backend TBD at the step. |
| Landing site | Nothing. | Marketing site: product, plans (after `4.6`), bot link, channel link. |
| Telegram channel | Nothing. | Human: channel + discussion group, comments in the group only. Bot: link in `/start` `/help`. |
| Contributors | Nothing (`discount_percent` already covers manual 100% off). | Manual via admin first; optional GitHub link later. |
| Microservices | Keep one `cmd/bot`. Do not split. | `4.23` adds `cmd/web` for the Mini App. `4.21` adds `cmd/worker` and keeps `cmd/bot` + `cmd/web` sharing `internal/`. Extract network services only if `4.9`/`4.17` show a need. |
| Database | SQLite file, WAL, one writer, TEXT timestamps (MVP). | Postgres only after `4.1.3`. Compose + CI service. Adapter + row locks. Managed DB in `4.3.x`. Partitioning in `4.9`. |

## Locked product decisions

- **Name / path:** `finbot` at `~/Projects/finbot`
- **Language of product:** Go 1.27
- **Isolation:** every row scoped by Telegram user ID; never leak another user’s banks
- **UX:** slash commands + inline buttons. Example: `/add` → tap bank → type amount. Shortcuts allowed: `/add Travelling 100`. Bank names may contain spaces. Command-line args after `/newbank` are the **entire name**; include-in-total is never parsed from that line.
- **Bot language:** English through Stage 3. All user-facing strings live in `internal/text`, except the release note, which is only `internal/release/note.md`. Catalog is locale-keyed with **only `en` loaded**. `/language` and extra catalogs are `4.12`.
- **Chat hygiene:** keep slash commands, outcomes, `/feedback` body, and `Canceled.`. Edit one bot prompt per flow; delete typed answers. Policy: [`areas/telegram.md`](areas/telegram.md).
- **Command order:** one in-memory FIFO of pending updates **per Telegram user** in the telegram adapter (not Cache, not the database). Details: [`areas/telegram.md`](areas/telegram.md).
- **Emojis:** sparse, office/finance style. No emoji on errors, wizard prompts, or `/help` lines. Baseline: [`areas/telegram.md`](areas/telegram.md).
- **Remove bank:** delete the bank and all of its balances (not reset-to-zero)
- **Rename bank:** `/rename` picks a bank then asks for the new name (shortcut: `/rename Travelling`). If the full arg is not a bank, `/rename Travelling Holiday` renames bank `Travelling` to `Holiday`. Unique per user stays case-insensitive. Recasing the same bank is allowed.
- **Include in total:** asked when creating a bank; user can toggle later (`/toggle`)
- **Money:** `int64` minor units (cents). Display is `FormatMoney` (`$10.00`, `€10.00`, `10.00 UAH`) with a `.` in every language. Every currency uses 2 decimal places, including JPY and USDT. A bank holds one balance per currency (`4.14.2`). Cross-currency `/transfer`, including inside one bank, is `4.14.1` and `4.14.3`.

### Currencies and FX

Specified 2026-11-08, revised 2026-11-09. Display, grouped totals, and the picker shipped in `4.13.1`–`4.13.3` as one balance per bank. The rule going forward is one balance per currency inside a bank. `4.14.1` rates, `4.14.2` balances, and `4.14.3` FX transfer are shipped.

- **Storage.** Until `4.14.2`, money is `banks.balance_cents` plus `banks.currency` (`TEXT NOT NULL DEFAULT 'USD'`). `4.13.1` sets every existing bank to `USD` and adds `users.last_currency TEXT NOT NULL DEFAULT 'USD'`. `4.14.2` moves money to `bank_balances (bank_id, currency, balance_cents)`, primary key `(bank_id, currency)`, `ON DELETE CASCADE`. It copies each current balance, then drops `banks.balance_cents` and `banks.currency`. A currency exists in a bank when that row exists. A zero row stays. `include_in_total` stays on the bank, so every balance in it is included or excluded together.
- **Codes.** `USDT`, or an active ISO 4217 code accepted by `golang.org/x/text/currency.ParseISO`. Input is trimmed and uppercased. Symbols, names, and other crypto (`BTC`) are invalid.
- **Display.** `USD` is `$10.00` / `-$10.00`. `EUR` is `€10.00` / `-€10.00`. Everything else is `10.00 UAH` / `10.00 USDT` / `-10.00 UAH`. Never print the letters `USD` or `EUR`. Never show a bare amount. From `4.14.2`, `/bank`, `/banks`, and the list inside `/all` are a header plus one bullet per balance, in the total order, zeros included. The include flag is on the header: `Travelling (in total):` then `• $240.00`. `/newbank` creates the first balance at `0`, so the new bank shows that zero line.
- **Totals.** `/total` and the total block of `/all` list one sum per currency. Order: `USD`, `EUR`, `USDT`, then other codes A→Z. No exchange math. No included banks → a single `$0.00`. From `4.14.2` the sum is over `bank_balances` of included banks. A bank with two currencies contributes to two groups.
- **Single-bank ops.** `/add`, `/spend`, and `/set` name a bank and a currency, then take a number (`10`, `10.5`, `10.50`). A currency token on the amount (`$100`, `100 USD`) is still an invalid amount. `/add` and `/set` create a missing balance. `/spend` of a missing currency writes nothing. There is no command to drop one currency. Negative balances stay allowed.
- **Choose.** `/newbank` asks after the include-in-total question. One row: `€`, `$`, `USDT`. The prompt says a different code can be typed (`UAH`). If `last_currency` is some other valid code, that code is a fourth button on the right. The chosen code is the first balance at `0`. Remember the last code the user actually applied.
- **Change.** `4.13.3` shipped `/currency` as a relabel that keeps the cents. `4.14.2` removes the command, the menu entry, the help line, and the callbacks. Historical `currency` operation rows stay. Nothing writes new ones. `last_currency` still updates when a code is applied (`/newbank`, `/add`, `/spend`, `/set`, `/transfer`).
- **Shortcuts.** Currency and amount are the rightmost tokens, so a bank name may contain spaces: `/add Holiday Fund 100 PLN`. An existing bank whose name is the full text wins before that split. `/add Travelling 100` still works when that bank has one balance. With several, the bank and the amount are kept and the bot asks for the currency.
- **Transfer.** The amount is a number in the source currency. Same currency, two banks: write immediately, no quote, and create the destination balance when it is missing (`4.14.2`). Different currencies quote a rate, show both amounts, and write only after Yes (`4.14.3`). That includes two currencies in the same bank. The same bank and the same currency is rejected. Two banks: `A transfer of $10.00 from "A" to "B" will be 300.00 UAH, based on an exchange rate of 1:30. Confirm?` Same bank: `Converting $10.00 in "Travelling" will add 40.00 PLN, based on an exchange rate of 1:4. Confirm?`
- **Free tier.** The one bank named `Total` (`4.5`) may hold several balances. `/add`, `/spend`, and `/set` use these currency rules. No separate currency limit.
- **Rates.** Fawaz Ahmed’s currency API, no key. Primary `cdn.jsdelivr.net` `@fawazahmed0/currency-api` USD JSON, fallback `latest.currency-api.pages.dev`. Cache in Redis (`fx:usd`). `FX_FRESH_TTL` (default `1h`) is how long a cached quote is reused. `FX_CACHE_TTL` (default `24h`) is how long Redis keeps the last good payload. `FX_HTTP_TIMEOUT` (default `3s`) is the timeout of one fetch attempt. Unset or blank keeps those defaults. No hardcoded table and no operator token.
- **Config knobs:** operator-tunable TTLs, durations, and limits are environment variables with the default in code. Each kind of data has its own variable (`BOT_TTL` is only the FSM). Pool sizes and statement timeouts stay code constants.
- **Negative balances:** allowed. **Negative add/spend amounts are invalid**; use `/spend` / `/set` instead
- **Bank names:** unique per user, compared case-insensitively. Unicode allowed. Store the name as the user typed it
- **Operations log:** append-only on add/spend/set/delete/rename/currency/transfer. From `4.14.2`, add/spend/set/transfer rows store `operations.currency`. Rename, delete, and historical `currency` rows leave it NULL. A new delete is one row with `amount_cents` 0. `4.14.3` adds `dest_currency`, `dest_amount_cents`, and `fx_rate` on a converted transfer; same-currency rows leave them NULL. **No `/history` until `4.10`.** Finance tips are `4.11`.
- **Auth:** Telegram user ID is identity. No extra login
- **Stage 4 database:** PostgreSQL only (not MongoDB, not a long-lived SQLite fallback). Runtime is Postgres after `4.1.3`. Work was split: `4.1.1` Compose/CI/`Open`/baseline schema; `4.1.2` same repository ports + `FOR UPDATE` / lock order / deadlock retry; `4.1.3` wired `cmd/bot` and deleted the SQLite adapter. Baseline Postgres schema — do not replay SQLite `001`–`003`. Local Compose; CI uses a GitHub Actions Postgres service. SQLite → Postgres copy was best-effort (no real users; leftover personal SQLite data may be dropped). Managed hosting, TLS, backups → `4.3.x` (Railway worker + Railway Postgres/Redis; design [`2026-09-09-hosting-design.md`](../superpowers/specs/2026-09-09-hosting-design.md)). Partitioning, PgBouncer, replicas, rate limits → `4.9`. Design: [`docs/superpowers/specs/2026-09-09-postgresql-migration-design.md`](../superpowers/specs/2026-09-09-postgresql-migration-design.md).
- **Stage 4 Cache:** Redis only after `4.2.2` (not a long-lived in-memory production fallback). Redis is the **FSM session store** (JSON blob, 10-minute sliding TTL on save). It is **not** a cache of banks/totals — Postgres stays SoR for money. Exchange-rate JSON is the exception (`4.14.1`, key suffix `fx:usd`). Work is split: `4.2.1` Compose/CI/`Open`/`ports.Cache`; `4.2.2` wires `cmd/bot`. `memorycache` remains for unit tests only. Pending FIFO stays in-process until `4.9`. Key prefix `finbot:v1:` so `4.9` can add rate-limit/lock keys without a Redis rewrite. Managed Redis / `rediss://` → `4.3.x`. Token bucket, replica locks, optional snapshot cache → `4.9`. Design: [`docs/superpowers/specs/2026-09-09-redis-cache-design.md`](../superpowers/specs/2026-09-09-redis-cache-design.md).
- **Trial:** duration configurable (`TRIAL_DURATION`, default **7 days**). `0` means no trial. Negative values are rejected. `trial_ends_at` is **frozen at first signup**. Enforcement is `4.5`; how the helper behaves today: [`areas/billing.md`](areas/billing.md).
- **Whitelist:** not a boolean. Admin assigns a **discount percent** per user: `100` = totally free, `50` = 50% off, or any 0–100. `NULL` = not on the whitelist. Enforcement `4.5`+.
- **Post-trial UX (`4.5`):** unpaid users get a **limited free tier**, not a hard block. One bank named `Total`, which may hold several currencies; only `/add` `/spend` `/set` plus `/start` `/help` `/feedback` `/cancel`. Extra-bank commands promote paid. Trial, paid, and 100% whitelist stay full.
- **Paid inactivity (`4.4`):** paid users and 100% whitelist are kept longer (or exempt). Free/trial use the short warn-then-delete window. Exact TTLs at that step.
- **Payment strategy:** dedicated step `4.6`. Provider, prices, and checkout flow are **TBD with the user** before that step. Do not pick Stripe vs Telegram Stars vs something else now.
- **Deployment shape:** `cmd/bot` long-polls today. `4.23` adds public `cmd/web` for the Mini App. Stay a **modular monolith** through `4.21` (`cmd/bot`, `cmd/worker`, `cmd/web` sharing `internal/`) unless `4.9`/`4.17` show a need to extract network services.

### Automations

Specified 2026-12-23. Work is split: `4.22.1` model → `4.22.2` manage → `4.22.3` run add/spend → `4.22.4` fill-to-cap.

- **What.** A named, saved list of bank operations. Creating, resetting, inspecting, or deleting an automation does not change balances. The user runs it when they choose. It is not a calendar job and not tied to salary. A monthly `Salary` split is the release-note example only.
- **Steps.** `add`, `spend`, or `fill` (fill-to-cap). Each step names a bank, a currency, and an amount (the cap, for fill). Order is the order they were defined. Add and spend use the same amount rules as `/add` and `/spend`.
- **Manage.** `/newautomation` asks for a name, says the listed operations are not applied yet, then collects steps until **Finish** (Finish stays on screen for the whole loop). `/resetautomation` picks an existing automation and replaces its steps from scratch; the name stays. `/deleteautomation` picks one and confirms. `/automations` answers with one row button per automation. A tap offers **See operations** and **Run**. See operations prints the recipe, for example `Travelling += $250.00` and `Unplanned fill to $500.00`.
- **Run.** Show the recipe, then Yes/No. Yes applies every step in one transaction. No, `/cancel`, a missing bank, a spend of a missing currency, or a missing FX rate writes nothing. Add of a missing currency creates that balance. Spend of a missing currency fails the whole run, same as `/spend`.
- **Fill to cap.** Convert every balance on that bank into the step currency, sum, and add only the shortfall in the step currency. Already at or above the cap → add nothing and do not reduce. `/all` and `/total` still never convert.
- **Names.** Unique per user, case-insensitive, same idea as bank names. Store `bank_id` on a step so a rename keeps working. `/delete` of a bank stays allowed; a later run fails until the automation is reset or deleted.
- **Free tier.** Automation commands are extra-bank commands. After `4.5`, they promote paid.

### Telegram Mini App

Specified 2026-12-24. Work is split: `4.23.1` product lock → `4.23.2` service boundary → `4.23.3` HTTP API → `4.23.4` HTTPS hosting → `4.23.5` shell → `4.23.6`–`4.23.11` ledger screens → `4.23.12` chat coexistence. `4.23` is the next Stage 4 pickup, ahead of `4.5`.

- **Surfaces.** Mini App is the daily ledger UI. Chat keeps every slash command, shortcut, wizard, and notification. A Mini App write does not post an outcome to the chat.
- **Architecture.** Service use cases stay the product API. Chat remains a Telegram adapter. Mini App is Svelte + Vite static files plus a JSON HTTP adapter in `cmd/web`. Telegram SDK calls sit behind a frontend `platform` module so a later website can replace chrome. Identity stays Telegram user id. A non-Telegram login is decided at the website/mobile step, not in `4.23`.
- **Auth.** Server validates Mini App `initData` with the bot token and rejects stale `auth_date`. `WEBAPP_AUTH_TTL` is that max age. Do not reuse `BOT_TTL`. Every authenticated call upserts the user and counts as activity.
- **Money.** Wire amounts are integer cents. Display matches `FormatMoney`. Clients do not own money rules. Mutating HTTP calls send `Idempotency-Key`.
- **UX.** Native Telegram look from `themeParams`. Locales `en` / `ru` / `uk` / `md` from `users.locale`. Tabs: Home, Banks, Automations, Settings. v1 matches today’s chat ledger: banks, add/spend/set, transfer/FX, automations, language, feedback. No history until `4.10`. No checkout until `4.6` / `4.7`.
- **Launch.** Staging bot and production bot use different HTTPS URLs. Main Mini App, menu button, and `?startapp` open the app. v1 reads `start_param` and still opens Home.
- **Hosting.** Second Railway service for `cmd/web` with public TLS. Bot stays a private long-poll worker, replica 1.
- **Later clients.** Website and mobile reuse the HTTP API. They do not reuse chat FSM, shortcuts, or `v1:` callbacks.
- **`4.5` after Mini App.** Trial and free-tier enforcement must use the service access helper so chat and Mini App cannot diverge.

## Entitlement

Access after Stage 3 is decided in this order:

1. **In trial** (`now < TrialEndsAt`) → full access, free
2. **Whitelist 100%** (`DiscountPercent == 100`) → full access, free, no time limit
3. **Paid** (active plan from `4.7`) → full access
4. **Whitelist 1–99%** → after trial, limited free tier until they pay the discounted price from `4.6` / `4.7`; then full access
5. **No whitelist, trial over, not paid** → **limited free tier** (not a hard block): one bank named `Total`; only `/add` `/spend` `/set` plus `/start` `/help` `/feedback` `/cancel`. Commands that need extra banks (`/newbank`, `/delete`, `/toggle`, `/rename`, `/transfer`, `/newautomation`, `/resetautomation`, `/deleteautomation`, `/automations`, …) promote paid features.

Today the helper always returns full access. See [`areas/billing.md`](areas/billing.md). Owner must whitelist themselves at 100% before enabling `4.5`.

Admin can add, change, or revoke a user’s discount at any time (`4.8`).
