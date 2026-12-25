# Billing hooks (current)

Columns live in [`persistence.md`](persistence.md). Product order lives in [`../requirements.md`](../requirements.md#entitlement). This file is **semantics of what already exists**. Do not implement trial enforcement, checkout, or admin CRUD here — those are `4.5`–`4.8`.

## What the code does now

- `User.LastActivityAt` updated on every successful interaction, including every authenticated Mini App API call (`UpsertUser`). A Mini App-only user is not treated as inactive. A background job in `cmd/bot` uses it for inactivity warn/delete (`INACTIVITY_TTL`, default `2880h`; job interval `INACTIVITY_INTERVAL`, default `168h`). After 75% of the TTL with no activity the job sends a Telegram warning and stores `users.inactivity_warned_at`. After a further 25% of the TTL with still no activity it deletes the user row (banks, balances, operations, automations cascade) and the Redis FSM key `fsm:<id>`. Any later activity clears `inactivity_warned_at`. Users with `plan = paid` are skipped. Until `4.7` nobody is `paid`, so every current user is in scope. 100% whitelist is not exempt.
- `User.Plan` stored (`trial` / `free` now; `paid` is recognized by inactivity skip; paid plans are wired in `4.7`)
- `User.TrialEndsAt` set **once** on first upsert (`now + TRIAL_DURATION`). Never refresh it on later messages
- `User.DiscountPercent` optional (`*int`): `nil` = not whitelisted; `100` = free; `50` / `30` / custom = that % off after trial. Unused until `4.5`+
- Config `TRIAL_DURATION` (default `168h` / 7 days) is loaded. Trial is **not** enforced
- `users.referred_by` nullable Telegram id; set **once** from `/start` payload (set-if-null). Self-referral ignored. No rewards until `4.15`
- `Entitlement` helper **always returns full access**. Tests: always-allow. Paywall enforcement is [`../steps/4.05-trial.md`](../steps/4.05-trial.md)
- Mini App Settings shows a plan line from `GET /v1/me`: trial (with `trial_ends_at`), free, or paid. Until `4.5`, the line still says full access and includes later free-tier wording. There is no price and no payment button. Checkout stays `4.6` / `4.7`
- Do **not** add a Billing port until `4.6`–`4.7`

## Later (step files only)

| Topic | Step |
| --- | --- |
| Enforce trial + limited free tier | [`4.05`](../steps/4.05-trial.md) |
| Payment strategy (provider TBD with the user) | [`4.06`](../steps/4.06-payment-strategy.md) |
| Wire `Plan` / paid-through to that strategy | [`4.07`](../steps/4.07-billing.md) |
| Telegram admin whitelist CRUD | [`4.08`](../steps/4.08-admin-whitelist.md) |
| Referral rewards | [`4.15`](../steps/4.15-referral.md) |
| Contributors promotions | [`4.16`](../steps/4.16-contributors.md) |
