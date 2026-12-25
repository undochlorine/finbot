<script lang="ts">
  import {
    ApiError,
    quoteTransfer,
    transferMoney,
    type Bank,
    type TransferInput,
    type TransferResult,
  } from "./lib/api";
  import {
    currencyButtonLabel,
    normalizeCurrencyInput,
    spendCurrencyButtons,
  } from "./lib/banks";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
  import { currencyUnit, formatMoney, formatRate, sortBalances } from "./lib/money";
  import type { Platform } from "./lib/platform";
  import {
    acceptTransferAmount,
    destCurrencyButtons,
    skipDestCurrency,
    skipSourceCurrency,
    transferGate,
  } from "./lib/transfer";

  type Step =
    | "blocked"
    | "from"
    | "source"
    | "to"
    | "dest"
    | "amount"
    | "confirm"
    | "done"
    | "declined";

  let {
    locale,
    initData,
    banks,
    lastCurrency,
    fromID,
    platform,
    onDone,
    onAdd,
    onCreate,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    banks: Bank[];
    lastCurrency: string;
    fromID?: number;
    platform: Platform;
    onDone: (notice?: string) => Promise<void>;
    onAdd: () => void;
    onCreate: () => void;
    onDirty: (dirty: boolean) => void;
  } = $props();

  const gate = $derived(transferGate(banks));
  let step = $state<Step>("blocked");
  let from = $state<Bank | undefined>();
  let to = $state<Bank | undefined>();
  let source = $state("");
  let dest = $state("");
  let typed = $state("");
  let amount = $state("");
  let destCents = $state(0);
  let rate = $state("");
  let quoteMoved = $state(false);
  let error = $state("");
  let saving = $state(false);
  let result = $state("");
  const submitKey = new SubmitKey();
  let askedFrom = $state(false);
  let askedSource = $state(false);
  let askedTo = $state(false);
  let askedDest = $state(false);

  const sourceChoices = $derived(from ? spendCurrencyButtons(from.balances) : []);
  const destChoices = $derived(
    to && source !== ""
      ? destCurrencyButtons(to.balances, source, lastCurrency, to.id === from?.id)
      : { existing: [] as string[], picker: [] as string[] },
  );
  const dirty = $derived(step !== "done" && step !== "declined" && step !== "blocked" && from !== undefined);
  const nativeMain = $derived(platform.nativeMainButton());
  const unit = $derived(currencyUnit(source));
  const showMain = $derived(
    step === "dest" || step === "amount" || step === "confirm" || step === "done" || step === "declined",
  );

  boot();

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    if (!showMain) {
      platform.hideMainButton();
      return;
    }
    platform.showMainButton(mainLabel(), () => {
      void confirm();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  function boot() {
    const startFrom = fromID === undefined ? undefined : banks.find((bank) => bank.id === fromID);
    if (gate === "empty" || gate === "blocked") {
      step = "blocked";
      return;
    }
    if (startFrom) {
      from = startFrom;
      const skipped = skipSourceCurrency(startFrom.balances);
      if (skipped === null) {
        askedSource = true;
        step = "source";
        return;
      }
      source = skipped;
      afterSource();
      return;
    }
    if (gate === "solo" && banks[0]) {
      from = banks[0];
      to = banks[0];
      const skipped = skipSourceCurrency(banks[0].balances);
      if (skipped === null) {
        askedSource = true;
        step = "source";
        return;
      }
      source = skipped;
      afterSource();
      return;
    }
    askedFrom = true;
    step = "from";
  }

  function mainLabel(): string {
    if (step === "dest") {
      return t(locale, "bank.continue");
    }
    if (step === "confirm") {
      return t(locale, "common.confirm");
    }
    if (step === "done" || step === "declined") {
      return t(locale, "bank.done");
    }
    return t(locale, "bank.transfer");
  }

  function afterSource() {
    if (gate === "solo" || banks.length === 1) {
      to = from;
      afterTo();
      return;
    }
    askedTo = true;
    step = "to";
  }

  function afterTo() {
    if (!from || !to || source === "") {
      return;
    }
    const skipped = skipDestCurrency(from.id, to, source);
    if (skipped !== null) {
      dest = skipped;
      askedDest = false;
      step = "amount";
      return;
    }
    askedDest = true;
    dest = "";
    typed = "";
    step = "dest";
  }

  function pickFrom(bank: Bank) {
    from = bank;
    source = skipSourceCurrency(bank.balances) ?? "";
    error = "";
    platform.haptic("light");
    if (source === "") {
      askedSource = true;
      step = "source";
      return;
    }
    afterSource();
  }

  function pickSource(code: string) {
    if (!from) {
      return;
    }
    if (code === "" || !sourceChoices.includes(code)) {
      error = t(locale, "currency.missing", { name: from.name, currency: code || typed.trim() });
      return;
    }
    source = code;
    error = "";
    platform.haptic("light");
    afterSource();
  }

  function pickTo(bank: Bank) {
    to = bank;
    error = "";
    platform.haptic("light");
    afterTo();
  }

  function pickDest(code: string) {
    if (!from || !to) {
      return;
    }
    if (code === "") {
      error = t(locale, "currency.invalid");
      return;
    }
    if (to.id === from.id && code === source) {
      error = t(locale, "transfer.same_bank_currency");
      return;
    }
    dest = code;
    typed = "";
    error = "";
    platform.haptic("light");
    step = "amount";
  }

  async function confirm() {
    if (saving) {
      return;
    }
    if (step === "done" || step === "declined") {
      await onDone(result);
      return;
    }
    if (step === "dest") {
      pickDest(normalizeCurrencyInput(typed));
      return;
    }
    if (step === "amount") {
      await submitAmount();
      return;
    }
    if (step === "confirm") {
      await commitFX();
    }
  }

  function payload(cents: number, confirmed?: number): TransferInput {
    const input: TransferInput = {
      from_bank_id: from?.id ?? 0,
      from_currency: source,
      to_bank_id: to?.id ?? 0,
      to_currency: dest,
      amount_cents: cents,
    };
    if (confirmed !== undefined) {
      input.confirmed_dest_cents = confirmed;
    }
    return input;
  }

  async function submitAmount() {
    if (saving) {
      return;
    }
    const cents = acceptTransferAmount(amount);
    if (cents === null) {
      error = t(locale, "amount.invalid");
      return;
    }
    if (from && to && from.id === to.id && source === dest) {
      error = t(locale, "transfer.same_bank_currency");
      return;
    }
    saving = true;
    error = "";
    try {
      if (source === dest) {
        const input = payload(cents);
        const next = await transferMoney(initData, input, submitKey.take(submitFingerprint(input)));
        submitKey.succeed();
        showSameSuccess(next, cents);
        return;
      }
      const quote = await quoteTransfer(initData, payload(cents));
      destCents = quote.dest_cents;
      rate = formatRate(quote.rate_label);
      quoteMoved = false;
      step = "confirm";
      platform.haptic("light");
    } catch (err) {
      handleWriteError(err);
    } finally {
      saving = false;
    }
  }

  async function commitFX() {
    const cents = acceptTransferAmount(amount);
    if (cents === null) {
      step = "amount";
      error = t(locale, "amount.invalid");
      return;
    }
    saving = true;
    error = "";
    try {
      const input = payload(cents, destCents);
      const next = await transferMoney(initData, input, submitKey.take(submitFingerprint(input)));
      submitKey.succeed();
      showFXSuccess(next, cents);
    } catch (err) {
      if (err instanceof ApiError && err.code === "quote_moved" && err.destCents !== undefined) {
        destCents = err.destCents;
        rate = formatRate(err.rateLabel ?? rate);
        quoteMoved = true;
        error = "";
        return;
      }
      handleWriteError(err);
    } finally {
      saving = false;
    }
  }

  function decline() {
    if (saving) {
      return;
    }
    quoteMoved = false;
    error = "";
    void onDone(t(locale, "transfer.cancelled"));
  }

  function showSameSuccess(next: TransferResult, cents: number) {
    const fromAfter = next.from.balances.find((row) => row.currency === source)?.amount_cents ?? 0;
    const toAfter = next.to.balances.find((row) => row.currency === dest)?.amount_cents ?? 0;
    result = t(locale, "transfer.done", {
      amount: formatMoney(cents, source),
      from: next.from.name,
      to: next.to.name,
      from_balance: formatMoney(fromAfter, source),
      to_balance: formatMoney(toAfter, dest),
    });
    platform.haptic("medium");
    void onDone(result);
  }

  function showFXSuccess(next: TransferResult, cents: number) {
    const sourceAfter =
      (next.from.id === next.to.id ? next.to : next.from).balances.find((row) => row.currency === source)
        ?.amount_cents ?? 0;
    const destAfter = next.to.balances.find((row) => row.currency === dest)?.amount_cents ?? 0;
    if (next.from.id === next.to.id) {
      result = t(locale, "transfer.converted", {
        amount: formatMoney(cents, source),
        dest: formatMoney(destCents, dest),
        name: next.to.name,
        source,
        source_balance: formatMoney(sourceAfter, source),
        dest_code: dest,
        dest_balance: formatMoney(destAfter, dest),
      });
    } else {
      result = t(locale, "transfer.done_fx", {
        amount: formatMoney(cents, source),
        from: next.from.name,
        to: next.to.name,
        dest: formatMoney(destCents, dest),
        from_balance: formatMoney(sourceAfter, source),
        to_balance: formatMoney(destAfter, dest),
      });
    }
    platform.haptic("medium");
    void onDone(result);
  }

  function handleWriteError(err: unknown) {
    if (err instanceof ApiError && err.code === "invalid_amount") {
      step = "amount";
      error = t(locale, "amount.invalid");
      return;
    }
    if (err instanceof ApiError && err.code === "converted_amount_zero") {
      step = "amount";
      error = t(locale, "transfer.amount_too_small");
      return;
    }
    if (err instanceof ApiError && err.code === "rate_unavailable") {
      error = t(locale, "transfer.rate_unavailable");
      return;
    }
    if (err instanceof ApiError && err.code === "same_bank") {
      error = t(locale, "transfer.same_bank_currency");
      return;
    }
    if (err instanceof ApiError && (err.code === "banks_changed" || err.code === "bank_not_found")) {
      error = t(locale, "transfer.banks_changed");
      return;
    }
    if (err instanceof ApiError && err.code === "currency_not_in_bank") {
      step = askedSource ? "source" : "amount";
      error = t(locale, "currency.missing", { name: from?.name ?? "", currency: source });
      return;
    }
    if (err instanceof ApiError && err.code === "invalid_currency") {
      step = dest === "" ? "source" : "dest";
      error = t(locale, "currency.invalid");
      return;
    }
    error = t(locale, "common.error");
  }

  function bankBalances(bank: Bank): string {
    return sortBalances(bank.balances)
      .map((row) => formatMoney(row.amount_cents, row.currency))
      .join(" · ");
  }

  function sourceBalance(): string {
    const row = from?.balances.find((item) => item.currency === source);
    if (row === undefined) {
      return "";
    }
    return formatMoney(row.amount_cents, row.currency);
  }

  function amountLabel(): string {
    if (from && to && from.id === to.id && source !== dest) {
      return t(locale, "transfer.convert_amount", {
        source: currencyUnit(source),
        dest: currencyUnit(dest),
      });
    }
    if (source !== dest) {
      return t(locale, "transfer.amount_fx", {
        from: `${from?.name ?? ""} ${currencyUnit(source)}`.trim(),
        to: `${to?.name ?? ""} ${currencyUnit(dest)}`.trim(),
      });
    }
    return t(locale, "transfer.amount", { unit });
  }

  function retryQuote() {
    error = "";
    void submitAmount();
  }

  function confirmText(): string {
    const sourceAmount = formatMoney(acceptTransferAmount(amount) ?? 0, source);
    const destAmount = formatMoney(destCents, dest);
    if (from && to && from.id === to.id) {
      return t(locale, "transfer.confirm_convert", {
        amount: sourceAmount,
        name: from.name,
        dest: destAmount,
        rate,
      });
    }
    return t(locale, "transfer.confirm", {
      amount: sourceAmount,
      from: from?.name ?? "",
      to: to?.name ?? "",
      dest: destAmount,
      rate,
    });
  }

  export function back() {
    if (saving) {
      return true;
    }
    if (step === "done" || step === "declined" || step === "blocked") {
      return false;
    }
    if (step === "confirm") {
      step = "amount";
      quoteMoved = false;
      error = "";
      return true;
    }
    if (step === "amount") {
      amount = "";
      error = "";
      if (askedDest) {
        step = "dest";
        dest = "";
        return true;
      }
      if (askedTo) {
        step = "to";
        to = undefined;
        dest = "";
        return true;
      }
      if (askedSource) {
        step = "source";
        source = "";
        dest = "";
        return true;
      }
      if (askedFrom) {
        step = "from";
        from = undefined;
        source = "";
        dest = "";
        return true;
      }
      return false;
    }
    if (step === "dest") {
      error = "";
      typed = "";
      dest = "";
      if (askedTo) {
        step = "to";
        to = undefined;
        return true;
      }
      if (askedSource) {
        step = "source";
        source = "";
        return true;
      }
      return false;
    }
    if (step === "to") {
      error = "";
      to = undefined;
      if (askedSource) {
        step = "source";
        source = "";
        return true;
      }
      if (askedFrom) {
        step = "from";
        from = undefined;
        source = "";
        return true;
      }
      return false;
    }
    if (step === "source") {
      error = "";
      source = "";
      if (askedFrom) {
        step = "from";
        from = undefined;
        return true;
      }
      return false;
    }
    return false;
  }
</script>

<section class="form">
  {#if step === "blocked"}
    <p>{t(locale, gate === "empty" ? "transfer.empty" : "transfer.need_currency_or_bank")}</p>
    <div class="row">
      {#if gate !== "empty"}
        <button class="ui-secondary" type="button" onclick={onAdd}>{t(locale, "bank.add")}</button>
      {/if}
      <button class="ui-primary" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
    </div>
  {:else if step === "from"}
    <p class="label">{t(locale, "transfer.from")}</p>
    <div class="stack">
      {#each banks as bank (bank.id)}
        <button class="ui-row" type="button" aria-label={bank.name} disabled={saving} onclick={() => pickFrom(bank)}>
          <span>{bank.name}</span>
          {#if bankBalances(bank) !== ""}
            <span class="money pick-balance">{bankBalances(bank)}</span>
          {/if}
        </button>
      {/each}
    </div>
  {:else if step === "source"}
    <p class="label">{t(locale, "transfer.source_currency", { name: from?.name ?? "" })}</p>
    <div class="chip-grid">
      {#each sourceChoices as code (code)}
        <button
          class="ui-chip"
          type="button"
          aria-label={currencyButtonLabel(code)}
          disabled={saving}
          onclick={() => pickSource(code)}
        >
          {currencyButtonLabel(code)}
          {#if from?.balances.find((row) => row.currency === code)}
            <small>
              {formatMoney(from.balances.find((row) => row.currency === code)?.amount_cents ?? 0, code)}
            </small>
          {/if}
        </button>
      {/each}
    </div>
  {:else if step === "to"}
    <p class="label">{t(locale, "transfer.to", { from: from?.name ?? "" })}</p>
    <div class="stack">
      {#each banks as bank (bank.id)}
        <button class="ui-row" type="button" aria-label={bank.name} disabled={saving} onclick={() => pickTo(bank)}>
          <span>{bank.name}</span>
          {#if bankBalances(bank) !== ""}
            <span class="money pick-balance">{bankBalances(bank)}</span>
          {/if}
        </button>
      {/each}
    </div>
  {:else if step === "dest"}
    <p class="label">{t(locale, "transfer.dest_currency", { name: to?.name ?? "" })}</p>
    <p class="hint">{t(locale, "bank.currency_hint")}</p>
    {#if destChoices.existing.length > 0}
      <div class="chip-grid">
        {#each destChoices.existing as code (code)}
          <button class="ui-chip" type="button" disabled={saving} onclick={() => pickDest(code)}>
            {currencyButtonLabel(code)}
          </button>
        {/each}
      </div>
    {/if}
    {#if destChoices.picker.length > 0}
      <div class="chip-grid">
        {#each destChoices.picker as code (code)}
          <button class="ui-chip" type="button" disabled={saving} onclick={() => pickDest(code)}>
            {currencyButtonLabel(code)}
          </button>
        {/each}
      </div>
    {/if}
    <input
      class="ui-field"
      bind:value={typed}
      placeholder={t(locale, "bank.currency_placeholder")}
      autocomplete="off"
      autocapitalize="characters"
      disabled={saving}
      oninput={() => {
        error = "";
      }}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          pickDest(normalizeCurrencyInput(typed));
        }
      }}
    />
  {:else if step === "amount"}
    <p class="label">{amountLabel()}</p>
    <div class="amount-wrap">
      <span class="unit">{unit}</span>
      <input
        class="ui-amount amount"
        bind:value={amount}
        inputmode="decimal"
        autocomplete="off"
        placeholder={t(locale, "amount.placeholder")}
        aria-label={amountLabel()}
        disabled={saving}
        oninput={() => {
          error = "";
        }}
        onkeydown={(event) => {
          if (event.key === "Enter") {
            void submitAmount();
          }
        }}
      />
    </div>
    {#if sourceBalance() !== ""}
      <p class="hint">{from?.name} · {sourceBalance()}</p>
    {/if}
  {:else if step === "confirm"}
    {#if quoteMoved}
      <p class="notice">{t(locale, "transfer.quote_moved")}</p>
    {/if}
    <div class="fx">
      <article class="fx-card">
        <p class="hint">{from?.name} · {currencyButtonLabel(source)}</p>
        <p class="money">{formatMoney(acceptTransferAmount(amount) ?? 0, source)}</p>
      </article>
      <article class="fx-card dest">
        <p class="hint">{to?.name} · {currencyButtonLabel(dest)}</p>
        <p class="hero money">{formatMoney(destCents, dest)}</p>
      </article>
      <p class="hint">{t(locale, "transfer.rate", { rate })}</p>
    </div>
    <p class="confirm-copy sr-only">{confirmText()}</p>
    <div class="confirm-stack">
      <button class="ui-primary" type="button" disabled={saving} onclick={() => confirm()}>
        {t(locale, "common.confirm")}
      </button>
      <button class="ui-secondary" type="button" disabled={saving} onclick={() => decline()}>
        {t(locale, "common.cancel")}
      </button>
    </div>
  {:else}
    <p>{result}</p>
  {/if}

  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
    {#if error === t(locale, "common.error") || error === t(locale, "transfer.rate_unavailable") || error === t(locale, "transfer.banks_changed")}
      <button class="ui-secondary" type="button" disabled={saving} onclick={() => retryQuote()}>
        {t(locale, "common.retry")}
      </button>
    {/if}
  {/if}

  {#if !nativeMain && showMain && step !== "confirm"}
    <button class="ui-primary" type="button" disabled={saving} onclick={() => confirm()}>
      {mainLabel()}
    </button>
  {/if}
</section>

<style>
  .form {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  p {
    margin: 0;
    line-height: 1.45;
  }

  .label,
  .hint,
  .notice,
  .confirm-copy {
    color: var(--app-hint);
  }

  .label {
    font-size: 13px;
    font-weight: 600;
  }

  .error {
    color: var(--app-destructive);
  }

  .stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  .confirm-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .amount-wrap {
    position: relative;
  }

  .unit {
    position: absolute;
    top: 50%;
    left: 16px;
    transform: translateY(-50%);
    color: var(--app-hint);
    font-size: 22px;
    font-weight: 650;
    pointer-events: none;
  }

  .amount-wrap .ui-amount {
    padding-left: 72px;
  }

  .ui-chip small {
    display: block;
    margin-top: 2px;
    color: var(--app-hint);
    font-size: 12px;
    font-weight: 560;
  }

  .fx {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .fx-card {
    padding: 14px 16px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .fx-card p + p {
    margin-top: 6px;
    font-size: 22px;
    font-weight: 700;
  }

  .fx-card.dest .hero {
    font-size: 32px;
    letter-spacing: -0.04em;
  }

  .pick-balance {
    color: var(--app-hint);
    font-weight: 650;
  }
</style>
