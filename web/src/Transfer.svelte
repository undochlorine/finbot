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
  import { currencyUnit, formatMoney } from "./lib/money";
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
    onDone: () => Promise<void>;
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
  let error = $state("");
  let saving = $state(false);
  let result = $state("");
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
      error = t(locale, "bank.currency_missing", { name: from.name, currency: code || typed.trim() });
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
      error = t(locale, "bank.invalid_currency");
      return;
    }
    if (to.id === from.id && code === source) {
      error = t(locale, "transfer.different_currency");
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
      await onDone();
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
      error = t(locale, "bank.invalid_amount");
      return;
    }
    if (from && to && from.id === to.id && source === dest) {
      error = t(locale, "transfer.different_currency");
      return;
    }
    saving = true;
    error = "";
    try {
      if (source === dest) {
        const next = await transferMoney(initData, payload(cents));
        showSameSuccess(next, cents);
        return;
      }
      const quote = await quoteTransfer(initData, payload(cents));
      destCents = quote.dest_cents;
      rate = quote.rate_label;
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
      error = t(locale, "bank.invalid_amount");
      return;
    }
    saving = true;
    error = "";
    try {
      const next = await transferMoney(initData, payload(cents, destCents));
      showFXSuccess(next, cents);
    } catch (err) {
      if (err instanceof ApiError && err.code === "quote_moved" && err.destCents !== undefined) {
        destCents = err.destCents;
        rate = err.rateLabel ?? rate;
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
    result = t(locale, "transfer.fx_not_done");
    step = "declined";
    error = "";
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
    step = "done";
    platform.haptic("medium");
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
    step = "done";
    platform.haptic("medium");
  }

  function handleWriteError(err: unknown) {
    if (err instanceof ApiError && err.code === "invalid_amount") {
      step = "amount";
      error = t(locale, "bank.invalid_amount");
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
      error = t(locale, "transfer.different_currency");
      return;
    }
    if (err instanceof ApiError && (err.code === "banks_changed" || err.code === "bank_not_found")) {
      error = t(locale, "transfer.banks_changed");
      return;
    }
    if (err instanceof ApiError && err.code === "currency_not_in_bank") {
      step = askedSource ? "source" : "amount";
      error = t(locale, "bank.currency_missing", { name: from?.name ?? "", currency: source });
      return;
    }
    error = t(locale, "common.error");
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
    <p>{t(locale, gate === "empty" ? "banks.empty" : "transfer.need_currency_or_bank")}</p>
    <div class="row">
      {#if gate !== "empty"}
        <button class="choice" type="button" onclick={onAdd}>{t(locale, "bank.add")}</button>
      {/if}
      <button class="choice" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
    </div>
  {:else if step === "from"}
    <p>{t(locale, "transfer.ask_from")}</p>
    <div class="stack">
      {#each banks as bank (bank.id)}
        <button class="choice" type="button" disabled={saving} onclick={() => pickFrom(bank)}>
          {bank.name}
        </button>
      {/each}
    </div>
  {:else if step === "source"}
    <p>{t(locale, "transfer.ask_source", { name: from?.name ?? "" })}</p>
    <div class="row">
      {#each sourceChoices as code (code)}
        <button class="choice" type="button" disabled={saving} onclick={() => pickSource(code)}>
          {currencyButtonLabel(code)}
        </button>
      {/each}
    </div>
  {:else if step === "to"}
    <p>{t(locale, "transfer.ask_to", { from: from?.name ?? "" })}</p>
    <div class="stack">
      {#each banks as bank (bank.id)}
        <button class="choice" type="button" disabled={saving} onclick={() => pickTo(bank)}>
          {bank.name}
        </button>
      {/each}
    </div>
  {:else if step === "dest"}
    <p>{t(locale, "transfer.ask_dest", { name: to?.name ?? "" })}</p>
    <p class="hint">{t(locale, "bank.currency_hint")}</p>
    {#if destChoices.existing.length > 0}
      <div class="row">
        {#each destChoices.existing as code (code)}
          <button class="choice" type="button" disabled={saving} onclick={() => pickDest(code)}>
            {currencyButtonLabel(code)}
          </button>
        {/each}
      </div>
    {/if}
    {#if destChoices.picker.length > 0}
      <div class="row">
        {#each destChoices.picker as code (code)}
          <button class="choice" type="button" disabled={saving} onclick={() => pickDest(code)}>
            {currencyButtonLabel(code)}
          </button>
        {/each}
      </div>
    {/if}
    <input
      bind:value={typed}
      placeholder={t(locale, "bank.currency_placeholder")}
      autocomplete="off"
      autocapitalize="characters"
      disabled={saving}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          pickDest(normalizeCurrencyInput(typed));
        }
      }}
    />
  {:else if step === "amount"}
    <p>{t(locale, "transfer.ask_amount", { from: from?.name ?? "", to: to?.name ?? "", unit })}</p>
    <input
      bind:value={amount}
      inputmode="decimal"
      autocomplete="off"
      disabled={saving}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          void submitAmount();
        }
      }}
    />
  {:else if step === "confirm"}
    <p>{confirmText()}</p>
    <div class="row">
      <button class="choice" type="button" disabled={saving} onclick={() => confirm()}>
        {t(locale, "common.confirm")}
      </button>
      <button class="choice ghost" type="button" disabled={saving} onclick={() => decline()}>
        {t(locale, "common.no")}
      </button>
    </div>
  {:else}
    <p>{result}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && showMain && step !== "confirm"}
    <button class="choice" type="button" disabled={saving} onclick={() => confirm()}>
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

  .hint {
    color: var(--app-hint);
  }

  .error {
    color: var(--app-destructive);
  }

  input {
    width: 100%;
    border: 1px solid var(--app-line);
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-section);
    color: var(--app-text);
    font: inherit;
  }

  .row,
  .stack {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .stack {
    flex-direction: column;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
    text-align: left;
  }

  .choice.ghost {
    background: var(--app-section);
    color: var(--app-text);
    border: 1px solid var(--app-line);
  }
</style>
