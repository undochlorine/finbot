<script lang="ts">
  import {
    addMoney,
    ApiError,
    setMoney,
    spendMoney,
    type Bank,
  } from "./lib/api";
  import {
    addCurrencyButtons,
    currencyButtonLabel,
    normalizeCurrencyInput,
    spendCurrencyButtons,
  } from "./lib/banks";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import { currencyUnit, formatMoney } from "./lib/money";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
  import { acceptAmount, skipSpendCurrency, successBalance, type MoneyFlow } from "./lib/ops";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    bank,
    lastCurrency,
    flow,
    platform,
    onDone,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    bank: Bank;
    lastCurrency: string;
    flow: MoneyFlow;
    platform: Platform;
    onDone: (notice?: string) => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  const skipped = $derived(flow === "spend" ? skipSpendCurrency(bank.balances) : null);
  let step = $state<"currency" | "amount" | "done">("currency");
  let currency = $state("");
  let typed = $state("");
  let amount = $state("");
  let error = $state("");
  let saving = $state(false);
  let result = $state("");
  const submitKey = new SubmitKey();

  const addChoices = $derived(addCurrencyButtons(bank.balances, lastCurrency));
  const spendChoices = $derived(spendCurrencyButtons(bank.balances));
  const allowTyped = $derived(flow !== "spend");
  const dirty = $derived(step !== "done" && (currency !== "" || typed.trim() !== "" || amount.trim() !== ""));
  const nativeMain = $derived(platform.nativeMainButton());
  const unit = $derived(currencyUnit(currency));

  $effect(() => {
    if (skipped !== null && step === "currency" && currency === "") {
      currency = skipped;
      step = "amount";
    }
  });

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    if (step === "currency" && !allowTyped) {
      platform.hideMainButton();
      return;
    }
    const label =
      step === "currency"
        ? t(locale, "bank.continue")
        : step === "done"
          ? t(locale, "bank.done")
          : t(locale, confirmKey());
    platform.showMainButton(label, () => {
      void confirm();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  function confirmKey(): "bank.add" | "bank.spend" | "bank.set" {
    switch (flow) {
      case "add":
        return "bank.add";
      case "spend":
        return "bank.spend";
      case "set":
        return "bank.set";
    }
  }

  function askCurrency(): string {
    switch (flow) {
      case "add":
        return t(locale, "add.currency", { name: bank.name });
      case "spend":
        return t(locale, "spend.currency", { name: bank.name });
      case "set":
        return t(locale, "set.currency", { name: bank.name });
    }
  }

  function askAmount(): string {
    switch (flow) {
      case "add":
        return t(locale, "add.amount", { name: bank.name, unit });
      case "spend":
        return t(locale, "spend.amount", { name: bank.name, unit });
      case "set":
        return t(locale, "set.amount", { name: bank.name, unit });
    }
  }

  async function confirm() {
    if (saving) {
      return;
    }
    if (step === "done") {
      await onDone(result);
      return;
    }
    if (step === "currency") {
      pickCurrency(normalizeCurrencyInput(typed));
      return;
    }
    await submit();
  }

  function pickCurrency(code: string) {
    if (code === "") {
      error = t(locale, "currency.invalid");
      return;
    }
    if (flow === "spend" && !spendChoices.includes(code)) {
      error = t(locale, "currency.missing", { name: bank.name, currency: code });
      return;
    }
    currency = code;
    typed = "";
    error = "";
    step = "amount";
    platform.haptic("light");
  }

  async function submit() {
    if (saving) {
      return;
    }
    const cents = acceptAmount(flow, amount);
    if (cents === null) {
      error = t(locale, "amount.invalid");
      return;
    }
    saving = true;
    error = "";
    try {
      const next = await apply(cents, submitKey.take(submitFingerprint({ flow, currency, cents })));
      submitKey.succeed();
      const balance = successBalance(next, currency);
      const shown = formatMoney(cents, currency);
      switch (flow) {
        case "add":
          result = t(locale, "add.done", { amount: shown, name: bank.name, balance });
          break;
        case "spend":
          result = t(locale, "spend.done", { amount: shown, name: bank.name, balance });
          break;
        case "set":
          result = t(locale, "set.done", { name: bank.name, balance });
          break;
      }
      platform.haptic("medium");
      await onDone(result);
      return;
    } catch (err) {
      if (err instanceof ApiError && err.code === "invalid_amount") {
        error = t(locale, "amount.invalid");
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_currency") {
        step = "currency";
        error = t(locale, "currency.invalid");
        return;
      }
      if (err instanceof ApiError && err.code === "currency_not_in_bank") {
        step = flow === "spend" && skipped !== null ? "amount" : "currency";
        error = t(locale, "currency.missing", { name: bank.name, currency });
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }

  async function apply(cents: number, idempotencyKey: string): Promise<Bank> {
    const input = { currency, amount_cents: cents };
    switch (flow) {
      case "add":
        return addMoney(initData, bank.id, input, idempotencyKey);
      case "spend":
        return spendMoney(initData, bank.id, input, idempotencyKey);
      case "set":
        return setMoney(initData, bank.id, input, idempotencyKey);
    }
  }

  export function back() {
    if (saving) {
      return true;
    }
    if (step === "done") {
      return false;
    }
    if (step === "amount" && skipped === null) {
      step = "currency";
      amount = "";
      error = "";
      return true;
    }
    return false;
  }
</script>

<section class="form">
  {#if step === "currency"}
    <p>{askCurrency()}</p>
    {#if allowTyped}
      <p class="hint">{t(locale, "bank.currency_hint")}</p>
    {/if}
    {#if flow === "spend"}
      <div class="chip-grid">
        {#each spendChoices as code (code)}
          <button class="ui-chip" type="button" disabled={saving} onclick={() => pickCurrency(code)}>
            {currencyButtonLabel(code)}
          </button>
        {/each}
      </div>
    {:else}
      {#if addChoices.existing.length > 0}
        <div class="chip-grid">
          {#each addChoices.existing as code (code)}
            <button class="ui-chip" type="button" disabled={saving} onclick={() => pickCurrency(code)}>
              {currencyButtonLabel(code)}
            </button>
          {/each}
        </div>
      {/if}
      {#if addChoices.picker.length > 0}
        <div class="chip-grid">
          {#each addChoices.picker as code (code)}
            <button class="ui-chip" type="button" disabled={saving} onclick={() => pickCurrency(code)}>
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
        oninput={() => {
          error = "";
        }}
        onkeydown={(event) => {
          if (event.key === "Enter") {
            pickCurrency(normalizeCurrencyInput(typed));
          }
        }}
      />
    {/if}
  {:else if step === "amount"}
    <p>{askAmount()}</p>
    <div class="amount-wrap">
      <span class="unit">{unit}</span>
      <input
        class="ui-amount amount"
        bind:value={amount}
        inputmode="decimal"
        autocomplete="off"
        placeholder={t(locale, "amount.placeholder")}
        aria-label={askAmount()}
        disabled={saving}
        oninput={() => {
          error = "";
        }}
        onkeydown={(event) => {
          if (event.key === "Enter") {
            void submit();
          }
        }}
      />
    </div>
    {#if bank.balances.find((row) => row.currency === currency)}
      <p class="hint">
        {formatMoney(
          bank.balances.find((row) => row.currency === currency)?.amount_cents ?? 0,
          currency,
        )}
      </p>
    {/if}
  {:else}
    <p>{result}</p>
  {/if}

  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && (step !== "currency" || allowTyped)}
    <button class="ui-primary" type="button" disabled={saving} onclick={() => confirm()}>
      {step === "currency"
        ? t(locale, "bank.continue")
        : step === "done"
          ? t(locale, "bank.done")
          : t(locale, confirmKey())}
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
</style>
