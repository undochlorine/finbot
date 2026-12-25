<script lang="ts">
  import {
    ApiError,
    createAutomation,
    resetAutomation,
    type Automation,
    type AutomationKind,
    type AutomationStep,
    type Bank,
  } from "./lib/api";
  import {
    acceptAutomationAmount,
    automationNameTaken,
    draftLines,
    recipeLines,
    skipAutomationSpendCurrency,
  } from "./lib/automations";
  import {
    addCurrencyButtons,
    currencyButtonLabel,
    normalizeCurrencyInput,
    spendCurrencyButtons,
  } from "./lib/banks";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import { currencyUnit } from "./lib/money";
  import type { Platform } from "./lib/platform";

  type DraftStep = {
    kind: AutomationKind;
    bank_id: number;
    bankName: string;
    currency: string;
    amount_cents: number;
  };

  type Step = "blocked" | "name" | "loop" | "bank" | "currency" | "amount" | "done";

  let {
    locale,
    initData,
    banks,
    automations,
    lastCurrency,
    mode,
    automation,
    platform,
    onDone,
    onCreateBank,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    banks: Bank[];
    automations: Automation[];
    lastCurrency: string;
    mode: "create" | "reset";
    automation?: Automation;
    platform: Platform;
    onDone: (notice?: string) => Promise<void>;
    onCreateBank: () => void;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let step = $state<Step>("name");
  let name = $state("");
  let kind = $state<AutomationKind>("add");
  let bank = $state<Bank | undefined>();
  let currency = $state("");
  let typed = $state("");
  let amount = $state("");
  let steps = $state<DraftStep[]>([]);
  let error = $state("");
  let extra = $state("");
  let saving = $state(false);
  let result = $state("");
  const submitKey = new SubmitKey();
  let askedCurrency = $state(false);

  const addChoices = $derived(bank ? addCurrencyButtons(bank.balances, lastCurrency) : { existing: [], picker: [] });
  const spendChoices = $derived(bank ? spendCurrencyButtons(bank.balances) : []);
  const allowTyped = $derived(kind !== "spend");
  const dirty = $derived(
    step !== "done" && step !== "blocked" && (name.trim() !== "" || steps.length > 0 || step !== "name"),
  );
  const nativeMain = $derived(platform.nativeMainButton());
  const unit = $derived(currencyUnit(currency));
  const shownDraft = $derived(draftLines(name, steps, locale));
  const showMain = $derived(
    step === "name" ||
      step === "loop" ||
      step === "amount" ||
      step === "done" ||
      (step === "currency" && allowTyped),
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
    if (banks.length === 0) {
      step = "blocked";
      return;
    }
    if (mode === "reset") {
      name = automation?.name ?? "";
      step = "loop";
    }
  }

  function mainLabel(): string {
    if (step === "name" || (step === "currency" && allowTyped)) {
      return t(locale, "bank.continue");
    }
    if (step === "loop") {
      return t(locale, "automation.finish");
    }
    if (step === "done") {
      return t(locale, "bank.done");
    }
    return kindLabel();
  }

  function kindLabel(): string {
    switch (kind) {
      case "spend":
        return t(locale, "automation.spend");
      case "fill":
        return t(locale, "automation.fill");
      default:
        return t(locale, "automation.add");
    }
  }

  function askCurrency(): string {
    const bankName = bank?.name ?? "";
    switch (kind) {
      case "spend":
        return t(locale, "automation.ask_spend_currency", { name: bankName });
      case "fill":
        return t(locale, "automation.fill_currency", { name: bankName });
      default:
        return t(locale, "automation.ask_add_currency", { name: bankName });
    }
  }

  function askAmount(): string {
    const bankName = bank?.name ?? "";
    switch (kind) {
      case "spend":
        return t(locale, "automation.ask_spend_amount", { name: bankName, unit });
      case "fill":
        return t(locale, "automation.fill_amount", { name: bankName, unit });
      default:
        return t(locale, "automation.ask_add_amount", { name: bankName, unit });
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
    if (step === "name") {
      acceptName();
      return;
    }
    if (step === "currency") {
      pickCurrency(normalizeCurrencyInput(typed));
      return;
    }
    if (step === "amount") {
      acceptAmount();
      return;
    }
    if (step === "loop") {
      await finish();
    }
  }

  function acceptName() {
    const next = name.trim();
    if (next === "") {
      error = t(locale, "automation.name_empty");
      return;
    }
    if (automationNameTaken(automations, next)) {
      error = t(locale, "automation.name_taken", { name: next });
      return;
    }
    name = next;
    error = "";
    extra = "";
    step = "loop";
    platform.haptic("light");
  }

  function beginKind(next: AutomationKind) {
    kind = next;
    bank = undefined;
    currency = "";
    typed = "";
    amount = "";
    error = "";
    extra = "";
    askedCurrency = false;
    step = "bank";
    platform.haptic("light");
  }

  function pickBank(next: Bank) {
    bank = next;
    error = "";
    platform.haptic("light");
    const skipped = skipAutomationSpendCurrency(kind, next.balances);
    if (skipped !== null) {
      currency = skipped;
      askedCurrency = false;
      step = "amount";
      return;
    }
    askedCurrency = true;
    currency = "";
    typed = "";
    step = "currency";
  }

  function pickCurrency(code: string) {
    if (!bank) {
      return;
    }
    if (code === "") {
      error = t(locale, "currency.invalid");
      return;
    }
    if (kind === "spend" && !spendChoices.includes(code)) {
      error = t(locale, "currency.missing", { name: bank.name, currency: code });
      return;
    }
    currency = code;
    typed = "";
    error = "";
    step = "amount";
    platform.haptic("light");
  }

  function acceptAmount() {
    if (!bank || currency === "") {
      return;
    }
    const cents = acceptAutomationAmount(kind, amount);
    if (cents === null) {
      error = t(locale, "amount.invalid");
      return;
    }
    steps = [
      ...steps,
      {
        kind,
        bank_id: bank.id,
        bankName: bank.name,
        currency,
        amount_cents: cents,
      },
    ];
    amount = "";
    error = "";
    extra = "";
    step = "loop";
    platform.haptic("light");
  }

  async function finish() {
    if (saving) {
      return;
    }
    if (steps.length === 0) {
      extra = t(locale, "automation.need_step");
      error = "";
      return;
    }
    saving = true;
    error = "";
    extra = "";
    const payload: AutomationStep[] = steps.map((item) => ({
      kind: item.kind,
      bank_id: item.bank_id,
      currency: item.currency,
      amount_cents: item.amount_cents,
    }));
    try {
      if (mode === "reset" && automation) {
        await resetAutomation(
          initData,
          automation.id,
          payload,
          submitKey.take(submitFingerprint({ id: automation.id, steps: payload })),
        );
        result = t(locale, "automation.reset_done", { name });
      } else {
        await createAutomation(
          initData,
          { name, steps: payload },
          submitKey.take(submitFingerprint({ name, steps: payload })),
        );
        result = t(locale, "automation.created", { name });
      }
      submitKey.succeed();
      platform.haptic("medium");
      await onDone(result);
      return;
    } catch (err) {
      handleSaveError(err);
    } finally {
      saving = false;
    }
  }

  function handleSaveError(err: unknown) {
    if (err instanceof ApiError && err.code === "automation_name_taken") {
      step = "name";
      error = t(locale, "automation.name_taken", { name });
      return;
    }
    if (err instanceof ApiError && err.code === "invalid_automation_name") {
      step = "name";
      error = t(locale, "automation.name_empty");
      return;
    }
    if (err instanceof ApiError && err.code === "empty_automation_steps") {
      extra = t(locale, "automation.need_step");
      return;
    }
    if (err instanceof ApiError && err.code === "invalid_currency") {
      error = t(locale, "currency.invalid");
      return;
    }
    error = t(locale, "common.error");
  }

  export function back() {
    if (saving) {
      return true;
    }
    if (step === "done" || step === "blocked") {
      return false;
    }
    if (step === "amount") {
      amount = "";
      error = "";
      if (askedCurrency) {
        step = "currency";
        currency = "";
        return true;
      }
      step = "bank";
      bank = undefined;
      currency = "";
      return true;
    }
    if (step === "currency") {
      typed = "";
      currency = "";
      error = "";
      step = "bank";
      bank = undefined;
      return true;
    }
    if (step === "bank") {
      error = "";
      step = "loop";
      return true;
    }
    if (step === "loop" && mode === "create") {
      extra = "";
      error = "";
      step = "name";
      return true;
    }
    return false;
  }
</script>

<section class="form">
  {#if step === "blocked"}
    <p>{t(locale, "banks.empty")}</p>
    <button class="ui-primary" type="button" onclick={onCreateBank}>{t(locale, "banks.create")}</button>
  {:else if step === "name"}
    <p class="label">{t(locale, "automation.name_ask")}</p>
    <input
      class="ui-field"
      bind:value={name}
      autocomplete="off"
      autocapitalize="words"
      disabled={saving}
      oninput={() => {
        error = "";
      }}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          acceptName();
        }
      }}
    />
  {:else if step === "loop"}
    <p class="hint">{t(locale, "automation.not_applied")}</p>
    {#if extra !== ""}
      <p>{extra}</p>
    {/if}
    {#if mode === "reset" && steps.length === 0 && automation}
      {#each recipeLines(automation, banks, locale) as line, index (index)}
        <p class="recipe money">{line}</p>
      {/each}
    {/if}
    {#if steps.length > 0}
      {#each shownDraft as line, index (index)}
        <p class="recipe money">{line}</p>
      {/each}
    {/if}
    <div class="chip-grid">
      <button class="ui-chip" type="button" disabled={saving} onclick={() => beginKind("add")}>
        {t(locale, "automation.add")}
      </button>
      <button class="ui-chip" type="button" disabled={saving} onclick={() => beginKind("spend")}>
        {t(locale, "automation.spend")}
      </button>
      <button class="ui-chip" type="button" disabled={saving} onclick={() => beginKind("fill")}>
        {t(locale, "automation.fill")}
      </button>
    </div>
    <button class="ui-primary" type="button" disabled={saving} onclick={() => finish()}>
      {t(locale, "automation.finish")}
    </button>
  {:else if step === "bank"}
    <p class="label">{t(locale, "automation.ask_bank")}</p>
    <div class="stack">
      {#each banks as item (item.id)}
        <button class="ui-row" type="button" disabled={saving} onclick={() => pickBank(item)}>
          {item.name}
        </button>
      {/each}
    </div>
  {:else if step === "currency"}
    <p>{askCurrency()}</p>
    {#if allowTyped}
      <p class="hint">{t(locale, "bank.currency_hint")}</p>
    {/if}
    {#if kind === "spend"}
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
        disabled={saving}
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
    <p class="label">{askAmount()}</p>
    <input
      class="ui-amount amount"
      bind:value={amount}
      inputmode="decimal"
      autocomplete="off"
      placeholder={t(locale, "amount.placeholder")}
      disabled={saving}
      oninput={() => {
        error = "";
      }}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          acceptAmount();
        }
      }}
    />
  {:else}
    <p>{result}</p>
  {/if}

  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && showMain && step !== "loop"}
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
  .hint {
    color: var(--app-hint);
  }

  .label {
    font-size: 13px;
    font-weight: 600;
  }

  .error {
    color: var(--app-destructive);
  }

  .recipe {
    margin: 0;
    padding: 8px 0;
    border-top: 1px solid var(--app-line);
  }

  .stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
</style>
