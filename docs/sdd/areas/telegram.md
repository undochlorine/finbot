# Telegram (current)

Bot surface, conversation FSM, chat hygiene, pending queue, emojis. Product rules: [`../requirements.md`](../requirements.md).

Production `Cache` is Redis (`internal/adapter/rediscache`, Compose/CI Redis, empty prefix → `finbot:v1:`). `memorycache` is unit tests only. Design: [`../../superpowers/specs/2026-09-09-redis-cache-design.md`](../../superpowers/specs/2026-09-09-redis-cache-design.md). `/history` is [`../steps/4.10-history.md`](../steps/4.10-history.md).

**FSM** (Finite State Machine) is the per-user conversation step (which command is in flight, waiting for a name vs a yes/no, pending bank name, …). Stored in Redis `Cache` with sliding TTL from `BOT_TTL` (default **1 hour**). Telegram owns the `Cache` interface. `ports.Cache` remains so adapters do not import telegram. FSM stores `prompt_id` (the bot message edited in place) and `sweep_ids` (typed answers to delete when the flow ends). **Not** the pending-command FIFO.

## Commands

The process registers these with Telegram `setMyCommands` on startup so clients show the Commands menu and `/` autocomplete. BotFather `/setcommands` is not required.

| Command | Flow |
| --- | --- |
| `/start` | Upsert user. If `locale` is empty/unknown, ask language (buttons: English, Русский, Українська, Moldovenească) then show the welcome in that catalog. If locale is already set, short intro and point to `/help`. Welcome mentions Open app. When `WEB_PUBLIC_URL` is HTTPS, the reply also has a Web App button and the chat menu button is set for that chat in the user's locale. First valid `/start <telegram-id>` stores `referred_by` if still null. Later payloads do not overwrite. Self-referral is ignored. No rewards until `4.15`. |
| `/help` | List commands (catalog-keyed; slash names stay English). Mentions Open app. HTTPS `WEB_PUBLIC_URL` attaches the same Web App button. Slash command lines stay. |
| `/language` | Re-offer the same language buttons. Persist `users.locale`. Command-menu descriptions stay English (`setMyCommands` is bot-wide). |
| `/newbank` | Ask name → duplicate-name error immediately if taken (stay on name) → else ask “Count in total?” yes/no buttons (or type `yes`/`no` or the catalog Yes/No) → currency. Shortcut: `/newbank Travelling`. Names may contain spaces, so `/newbank Holiday yes` is a bank named `Holiday yes`, not a name plus include flag. The bank is inserted only after a valid code. `/cancel` on the currency step writes nothing and does not change `last_currency`. |
| `/add` | Pick bank → currency → amount. Add does not skip the currency step when the bank has one currency. That step is how the next currency appears. A missing balance is created at the amount. |
| `/spend` | Pick bank → currency → amount. One existing currency skips the currency step. Only currencies already on the bank are offered. A missing currency writes nothing (`"Travelling" has no PLN.`) and stays on the step. An existing row may go negative. |
| `/set` | Pick bank → currency → amount. Does not skip the currency step when the bank has one currency. A missing balance is created at that amount, including a negative amount. |
| `/delete` | Pick bank → confirm button → delete bank. Cascade removes its balances. |
| `/bank` | Pick bank or arg → one card. The include flag is on the header. One bullet per balance, rank order, zeros included. A bank with no rows is the header only. |
| `/toggle` | Pick bank → flip `include_in_total` → confirm new state |
| `/banks` | Same card per bank, included and excluded. No total block |
| `/total` | One heading, then one amount per included currency. No conversion. No included banks → `$0.00` |
| `/all` | Full list, then the `/total` block. Excluded banks stay in the list and stay out of the block |
| `/cancel` | Clear the in-flight flow. Idle `/cancel` says nothing is pending. |
| `/feedback` | Ask for text → forward to `ADMIN_TELEGRAM_ID` (user id + username + body) → thank the user. If admin id is unset, say unavailable. No inbox table. |
| `/rename` | Pick bank (buttons or arg) → type the new name. Duplicate-name error stays on the name step. Recasing the same bank is allowed. Shortcut: `/rename Travelling`. If that full name is missing, `/rename Travelling Holiday` renames `Travelling` → `Holiday`. |
| `/transfer` | From-bank → source currency → to-bank (includes the source bank) → destination currency → amount. One source balance skips the source-currency step. Same currency writes immediately, creates a missing destination row, and does not quote. Different currencies, including two currencies in one bank, show both amounts and the rate (`1:30`) and write only after Yes (`v1:transfer:fx:ok` / `v1:transfer:fx:no`). The same bank and the same currency is rejected. Zero banks point at `/newbank`. One bank with one currency points at `/add` or `/newbank`. One bank with two or more currencies skips both bank steps. |
| `/newautomation` | Ask name → duplicate-name error stays on the name step → say the listed operations are not applied yet → collect `add`/`spend`/`fill` steps until **Finish**. Fill to cap uses the same currency buttons as Add, then a cap. Finish stays on screen for the whole loop, including before the first step. Finish with zero steps stays on the loop. Shortcut: `/newautomation Salary`. Zero banks point at `/newbank` and do not open the loop. Defining does not change balances. |
| `/resetautomation` | Pick an automation (buttons or name) → same step collection as create, from scratch. The name stays. **Finish** replaces the stored steps. `/cancel` keeps the old steps. Zero banks point at `/newbank`. |
| `/deleteautomation` | Pick an automation → confirm → delete the automation only. Banks stay. Shortcut: `/deleteautomation Salary`. |
| `/automations` | One row button per automation. Read-only: it does not replace an in-flight FSM. Empty list points at `/newautomation`. A tap offers **See operations** and **Run** on separate rows. See operations prints the recipe. Run shows `Run "Salary"?` plus confirm lines, then Yes/No. Yes applies add, spend, and fill in one transaction. No and `/cancel` write nothing. A missing FX rate on a fill writes nothing. |

**Later (`4.x`):** `/history`, finance tips, and paid-promo copy on extra-bank commands. `/currency` is removed. Historical `currency` rows stay readable. Nothing writes new ones.

**Empty state:** if the user has no banks, mutating/list commands say so and point to `/newbank`.

**Shortcuts:** put details after the slash command instead of waiting for a prompt. Bank names may contain spaces. Lookup is case-insensitive. Examples: `/newbank Travelling`, `/add Travelling 100`, `/add Holiday Fund 100 PLN`, `/spend Gifts 12.50`, `/set Live 0`, `/bank Travelling`, `/delete Travelling`, `/rename Travelling`, `/rename Travelling Holiday` (only if `Travelling Holiday` is not itself a bank). `/transfer` shortcuts use single-word bank names. `/transfer Holiday USD Gifts PLN 50` names both currencies. `/transfer Holiday USD PLN 50` converts inside one bank. `/transfer Holiday Gifts 50` uses each bank’s only balance: the same currency writes immediately, different currencies stop at the confirm. A longer name, or a shape that is not one of those, is the from-bank.

Money shortcuts split on whitespace, after a full-text bank match wins (including a name that ends in a number):

1. The full text is an existing bank → currency step, no amount yet.
2. The last token is a currency, the token before it is an amount, and the rest is an existing bank → use that currency. Add and set create a missing balance. Spend of a missing currency is an outcome and writes nothing.
3. The token before the last is an amount and the last token is not a currency (`100 BTC`) → invalid currency. No write.
4. The last token is an amount and the rest is an existing bank → one balance uses that currency; several balances keep the bank and the amount and ask for the currency. A bank named `USD` still matches here, because the amount is the last token.
5. Anything else is the unknown-bank outcome. An empty command stays the wizard.

`/transfer A B 50` uses those two single-balance banks. Equal codes write immediately and create a missing destination row. Different codes confirm instead of copying the source currency onto the destination. If either bank has several balances, the shortcut keeps the banks and the amount and asks for the missing currency. Amount shortcuts take a number only (`$100` and `100 USD` are invalid amounts when they are the amount token, not a trailing currency code).

Amount questions name the unit and still ask for a number: `How much should I add to "Travelling" (PLN)?`, `How much should I transfer from "A" to "B" ($)?` (source currency). `USD` is `$`, `EUR` is `€`, every other code is the code itself. Success for add, spend, set, and transfer names the currency that changed (`FormatMoney`) and that currency’s balance after. It does not list the bank’s other balances.

`/newbank` does **not** take a yes/no include flag or a currency on the same line. After the name is accepted, the bot asks whether the bank counts in the total, then asks for a currency. One row: `€`, `$`, `USDT` (`v1:ccy:EUR`, `v1:ccy:USD`, `v1:ccy:USDT`). If `last_currency` is a valid code outside those three, that code is a fourth button on the right. A typed code goes through `ParseCurrency`. Invalid text edits the prompt and stays on the step. No emoji on the currency prompt.

Add, set, and automation fill currency buttons: one row of currencies already on that bank (display label, rank order), then the picker row (`€`, `$`, `USDT`, plus `last_currency` when it is outside those three) with any code already shown removed. Spend and transfer source buttons are only the balances on that bank. Buttons reuse `v1:ccy:CODE`.

**Callback data:** versioned and namespaced, e.g. `v1:add:<bankID>`, `v1:rename:<bankID>`, `v1:ccy:EUR`, `v1:transfer:from:<bankID>`, `v1:transfer:to:<bankID>`, `v1:transfer:fx:ok`, `v1:transfer:fx:no`, `v1:language:<code>`, `v1:automation:<id>`, `v1:automation:see:<id>`, `v1:automation:run:<id>`, `v1:automation:run:ok`, `v1:automation:run:no`, `v1:automation:add`, `v1:automation:spend`, `v1:automation:fill`, `v1:automation:finish`, `v1:automation:bank:<bankID>`, `v1:automation:del:<id>`, `v1:automation:del:ok`, `v1:automation:del:no`, `v1:resetautomation:<id>`. The FX callbacks carry no amounts; the FSM holds the banks, both codes, and both cent amounts. Automation callbacks carry ids, not amounts; the FSM holds the draft. Run confirm callbacks carry no amounts; the FSM holds the automation id. There is no `v1:currency:` callback.

See-operations card, English source, one line per step, definition order, `FormatMoney`. Use the bank name as it is now. If the bank was deleted, keep the line and mark the bank as missing:

```text
Salary
Travelling += $250.00
Gifts += $100.00
Live -= $20.00
Unplanned fill to $500.00
```

Run confirm, English source. The name appears only in `Run "Salary"?`. Add and spend lines show the live starting balance of that currency. A fill line shows the live step-currency balance, the cap, and the shortfall that would be added. Two steps on one bank both show that starting balance. Fill confirm quotes rates to compute the shortfall; Yes recomputes quotes inside the transaction.

```text
Run "Salary"?
Travelling ($240.00) += $250.00
Live ($40.00) -= $20.00
Unplanned ($0.00) fill to $500.00 (+= $37.00)
```

Success lists each step's own before and after, definition order:

```text
💸 Ran "Salary".
Travelling $240.00 -> $490.00
Live $40.00 -> $20.00
```

**Inactivity warning:** the background job sends `InactivityWarning` from the user's catalog (`en` / `ru` / `uk` / `md`). Any later user message resets the inactivity clock. After the remaining 25% of `INACTIVITY_TTL` with no activity, that user's data is deleted.

**Release notes:** the only text is `internal/release/note.md`. On startup a background pass loads every user and sends the block for that user's locale (`en`, `ru`, `uk`, `md`), or the English block when the locale is empty or missing. A failed send is logged and is not retried. The pass does not record recipients. The same file text is not sent on a later start; a changed file is sent to everyone again. `RELEASE_NOTE=ignore` or `RELEASE_NOTE=off` sends nothing. A file whose whole text is `ignore`, `off`, or empty also sends nothing. Blank or unset `RELEASE_NOTE` sends the file.

Card shape, catalogs `en`, `ru`, `uk`, `md`:

```text
Travelling (in total):
• $240.00
• 600.00 USDT
```

```text
Gifts (not in total):
• 8.00 MDL
```

`/newbank` shows the new zero line (`• $0.00`). `/total` and the `/all` total block keep the heading and one sum per currency. No conversion.

## Chat hygiene

The chat should read as a ledger: what the user asked for, and what changed. Wizard steps are not history.

**Keep**

| Kind | Why |
| --- | --- |
| Slash commands (`/add`, `/add Travelling 100`, `/start`, `/help`, `/cancel`, …) | The user’s intent and timestamp. Shortcuts *are* the record. Deleting them feels like the bot eating the chat. |
| Outcomes | Created / added / spent / set / deleted / delete-cancelled / toggled / renamed / bank card / `/banks` / `/total` / `/all` / missing currency |
| Terminal errors | No banks, unknown bank from a shortcut, something went wrong, feedback unavailable, nothing to cancel, flow expired |
| The user’s `/feedback` body | The thanks line does not repeat it |
| `/cancel` + `Canceled.` | Abort should stay visible |

**Remove** (edit in place or delete)

| Kind | Why |
| --- | --- |
| Bot prompts | Ask name / include / currency / which bank / amount / delete confirm / new name / feedback ask. Same message is edited as the step advances; success edits it into the outcome and strips buttons. The currency prompt has no emoji. |
| Typed answers in a flow | Bank name, amount, yes/no, currency code — already restated in the outcome |
| Recovered validation prompts | Invalid amount/name, name taken: gone once the flow succeeds or is cancelled |
| Replaced flow | Starting `/spend` while `/add` is pending deletes the add wizard. No extra `Canceled.` |

**Mechanism:** FSM `prompt_id` is the one bot message to edit. `sweep_ids` are extra messages (typed answers) deleted on success, `/cancel`, or replace. During `/newautomation` and `/resetautomation`, an accepted typed name, bank, currency, or amount is deleted as soon as the draft restates it. Expired callback: edit that message to expired, strip buttons. Stale callback on a leftover message: delete it. Delete/edit failures are logged; the outcome still goes out.

**Do not delete:** slash commands, outcomes, `/feedback` text, `/start` `/help` `/banks` `/total` `/all` replies.

## Error / edge cases (handlers + service)

- Duplicate bank name (case-insensitive) → clear error, do not overwrite
- Unknown bank → error, offer `/banks`
- Invalid amount (empty, `abc`, `1.234`, overflow, **negative add/spend**) → error, ask again
- Negative add/spend is invalid; negative **balances** are still allowed (`/spend` below zero, `/set` to a negative)
- Delete last bank → allowed
- Concurrent updates from the **same** user → FIFO (not a SQLite race). Two different users may overlap.
- Very large amounts → reject if cents would overflow `int64`
- User with zero banks asking `/total` → `$0.00`. `/banks`, `/all`, and `/bank` with no banks still use the `/newbank` empty-state hint.
- `/rename`: unknown bank → error, offer `/banks`; name taken by **another** bank → stay on the name step; empty name → ask again; recasing the same bank succeeds. Slash args try the full remainder as the current name first; if missing, first word is the old name and the rest is the new name.
- `/transfer`: the same bank and the same currency, an invalid amount (including zero), a missing rate, No, and `/cancel` write nothing. A converted amount that rounds to zero stays on the amount step. A quote that changed before Yes does not write the stale amount; the confirm is replaced. A missing destination currency is created. Zero banks point at `/newbank`. One bank with one currency points at `/add` or `/newbank`. Single-word shortcuts are `Bank Currency Bank Currency Amount`, `Bank Currency Currency Amount`, and `Bank Bank Amount` when each bank has one balance. Anything else is the from-bank name.

Starting another flow command replaces the pending FSM. Read-only commands leave it in place. Plain text with no FSM stays silent. Expired callbacks (cache miss) ask to start over; stale callbacks (wrong in-flight flow) are ignored.

## Pending commands

`github.com/go-telegram/bot` runs each handler with `go` unless `WithNotAsyncHandlers` is set. Production `New()` sets that option **and** a per-user FIFO: enqueue stays on the single poll worker so a burst keeps Telegram order; drain still runs handlers so compact can see a waiting list. Middleware on the inner bot (`Start` never calls our `ProcessUpdate` wrapper).

**Keep handling every update**, in the order Telegram sent them (`update_id` / enqueue order), except for the compact rules below.

**Where:** `PendingCommands` lives in the telegram adapter (RAM). One FIFO per Telegram user id. Not FSM `Cache`. Not SQLite. Not Redis. One bot process now; a distributed queue is out of scope (`4.9` if replicas ever exist).

**How:** enqueue the update and return; one drain goroutine per busy user pops FIFO and calls `next`. Other users are not blocked. Cap **32** waiting items per user; if full, drop the **oldest waiting** item and `slog.Warn` (burst bound, not a product rate limiter).

**Same FIFO:** slash commands, typed FSM answers, and callbacks. A button must not race a later `/spend`.

The FIFO only orders. `WithNotAsyncHandlers` alone is not the fix: it serializes the whole process and never sees a burst as a list, so compact cannot run.

**Compact** is a pure function over the waiting slash-command items (not callbacks, not typed answers). Apply when a drain starts and after each processed item if anything is still waiting. Locked rules — do **not** simulate bank state (that would drop `/add Travelling 100` that follows `/newbank Travelling` in the same burst):

| Pattern | Keep | Drop |
| --- | --- | --- |
| Consecutive identical **idempotent** slash text (`/help`, `/start`, `/banks`, `/total`, `/all`, `/bank <name>`, `/automations`) | first | the rest of the run |
| Consecutive identical **empty wizard starts** (`/newbank`, `/add`, `/spend`, `/set`, `/delete`, `/toggle`, `/bank`, `/rename`, `/transfer`, `/newautomation`, `/resetautomation`, `/deleteautomation`, `/feedback`, `/language`, `/cancel` with no args) | first | the rest of the run |
| Empty wizard start whose **next waiting slash** is also a flow-start (would replace per FSM polish) | the later flow-start | the empty one. **Do not** drop if the next item is `/cancel`, `/help`, `/start`, `/banks`, `/total`, `/all`, `/automations`, or a typed/callback update |
| Consecutive identical `/newbank <same name>` | first | later copies (second would be name-taken) |
| Consecutive identical `/delete <same name>` | first | later copies (second would be unknown bank) |
| Consecutive identical `/newautomation <same name>` | first | later copies (second would be name-taken) |
| Consecutive identical `/deleteautomation <same name>` | first | later copies (second would be unknown automation) |

**Do not collapse:** `/add` `/spend` `/set` shortcuts even when the line is identical (two `/add Travelling 100` are two adds); two different automation names; non-consecutive duplicates (`/help` `/banks` `/help` runs help twice); callbacks; typed FSM answers; `/feedback` message bodies.

Collapsed items are **not** answered with an extra “skipped” line. The user’s slash messages stay in chat (hygiene keeps them).

Empty `/transfer` is an empty-wizard command for compact. `/currency` is not a command.

## Emojis

Alive, not noisy. Copy stays in `internal/text`. Prefer **one** leading emoji per user-facing outcome. Never a stack of them.

The table is a **baseline**, not a closed list. An implementer may add other office-ish / finance-ish emojis (e.g. 📊 🏦 💼 💰 📁 🧾 📌) on outcomes, lists, `/start`, or `/transfer`. Same taste: calm, useful, not cute spam.

| Copy | Baseline |
| --- | --- |
| `/start` welcome (first line) | 👋 |
| Bank created | ✅ |
| Added | 💸 |
| Spent | 💸 |
| Set | ✅ |
| Deleted | 🗑️ |
| Automation saved or reset | ✅ |
| Automation deleted | 🗑️ |
| Automation ran | 💸 |
| Toggled | ✅ |
| Feedback thanks | 🙏 |
| Renamed | ✏️ |
| Transferred | 💸 |

**No emoji** on `/help` lines, command-menu descriptions, errors, wizard prompts, `Canceled.`, or `Nothing to cancel.`. Lists (`/banks` `/total` `/all` `/bank`) may get a single restrained marker if it stays scannable.

## Mini App

The Mini App is a second client of the same service use cases. Chat commands above stay unchanged. A Mini App write does not post an outcome to the chat.

Open app: `/start` and `/help` mention it. On startup the bot calls `setChatMenuButton` with the English label when `WEB_PUBLIC_URL` is HTTPS. `/start` and `/help` then set that chat's menu button in the user's locale. Main Mini App and the BotFather menu URL are operator BotFather settings on that environment's HTTPS origin. The shell reads `start_param` and still opens Home.

Home shows grouped totals and every bank. Banks lists every bank. A card shows the include flag and one line per currency, zeros included. Display matches chat cards. Totals never convert. Empty ledger offers create bank.

Create: name → include yes/no → currency (`€`, `$`, `USDT`, plus `last_currency` when it is outside those three, plus a typed ISO/`USDT` code). Insert only after a valid code. First balance is `0`. A duplicate name (case-insensitive) stays on the name field and does not overwrite.

Tap a bank to add, spend, set, transfer, rename, toggle include-in-total, or delete. Rename is unique per user; recasing the same bank is allowed. Toggle flips `include_in_total` for every balance in that bank. Delete asks for confirm, then the bank and its balances go. Home and the list refresh after each write. Home and Banks also offer Transfer.

Add, spend, and set start from the open bank, then currency, then amount. Amount is a number (`10`, `10.5`, `10.50`). `$100` and `100 USD` stay on the amount form. Negative add/spend stay invalid. Zero is allowed. Negative set and negative balances stay allowed. Add and set do not skip currency when the bank has one balance, and they create a missing currency. Add and set currency buttons are balances already on the bank, then the picker (`€`, `$`, `USDT`, plus `last_currency` when it is outside those three) minus codes already shown; a typed ISO/`USDT` code is accepted. Spend offers only currencies already on the bank. One existing spend currency skips the currency step, matching chat `/spend`. Spend of a missing currency writes nothing. Success names only that currency’s new balance. `last_currency` updates on the server. Each submit sends a new `Idempotency-Key`. A second confirm or amount Enter while the write is in flight does not apply twice. Invalid amount stays on the form. Back stays on the form while the write is in flight.

Transfer starts from Home, Banks, or the open bank. From Home or Banks the flow is from bank → source currency → to bank (source bank allowed) → dest currency → amount in the source currency. Starting from a bank skips the from-bank step. One source balance skips the source-currency step. One bank with two or more currencies skips both bank steps and converts inside that bank. Zero banks stay on the empty create-bank state. One bank with one currency points at add or create bank. Transfer source buttons are only the balances on that bank. Dest currency buttons are balances already on the dest bank, plus the source code when it is missing on another bank, then the picker minus codes already shown; a typed ISO/`USDT` code is accepted. Same-bank dest hides the source code. Same bank and same currency is rejected. Zero or negative amount is rejected. Same currency writes immediately and creates a missing destination balance. Different currencies, including two currencies in one bank, quote both amounts and rate `1:N`, then Confirm. Confirm sends `confirmed_dest_cents`. A moved quote shows the new quote and writes nothing until the user confirms again. Missing rate writes nothing. A converted amount that rounds to zero stays on the amount step. No and Back write nothing. Quote omits `Idempotency-Key`. Each transfer write sends a new `Idempotency-Key`. A second confirm or amount Enter while the write is in flight does not apply twice. Back stays on the form while the write is in flight.

Automations lists every automation. Empty list offers create. Open one to see the recipe: current bank names, definition order, `FormatMoney`. A deleted bank stays on the line and is marked missing. Create asks for a name, says the listed operations are not applied yet, then collects add / spend / fill until Finish. Finish stays on screen for the whole loop. Finish with zero steps stays on the loop. A duplicate name (case-insensitive) stays on the name field. Zero banks point at create bank and do not open the loop. Draft steps live in the UI until Finish. Defining does not move money. Reset keeps the name and collects steps from scratch; Back before Finish keeps the old steps. Delete confirms and leaves banks. Add and fill currency buttons match add: balances already on the bank, then the picker minus codes already shown; a typed ISO/`USDT` code is accepted. Spend offers only currencies already on the bank. One existing spend currency skips the currency step. Run previews live balances; a fill line shows the live step-currency balance, the cap, and the shortfall. A fill whose bank is gone prints the recipe fill line and does not invent a shortfall. Yes calls `Run`. No writes nothing. Missing bank, missing spend currency, or missing rate writes nothing. Preview omits `Idempotency-Key`. Each create, reset, delete, or run write sends a new `Idempotency-Key`. A second Finish, Yes, or delete confirm while the write is in flight does not apply twice. Back stays on the form while the write is in flight. Fill still converts every balance on that bank into the step currency and adds only the shortfall. Totals still never convert.

Settings shows a plan line, language, feedback, and help. Language buttons are the same four as `/language`: English, Русский, Українська, Moldovenească (`en` / `ru` / `uk` / `md`). A tap writes `users.locale` through `PATCH /v1/me/locale` and reloads Mini App catalogs. The next chat reply uses that stored locale. Chat `/language` is unchanged. Feedback takes a text body and posts `POST /v1/feedback`. The web process forwards it to `ADMIN_TELEGRAM_ID` with user id, username, and body. If admin id is unset, Settings says feedback is unavailable. No inbox table. Help explains banks, totals, and that chat commands still work. Settings stays a tab, so Telegram MainButton remains the Send control while that tab is open. A local browser uses the in-app Send button. Each language or feedback write sends a new `Idempotency-Key`. A second language tap or Send while the write is in flight does not apply twice. Empty feedback stays on the form. A successful locale write still reloads catalogs if the following `/v1/me` read fails.

Telegram MainButton is the primary confirm on each form, and Send on the Settings tab. Closing confirmation is on while a create, rename, money, transfer, automation, or feedback draft is dirty. A local browser without Mini App `initData` uses in-app Back and confirm buttons.
