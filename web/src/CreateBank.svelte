<script lang="ts">
  import { ApiError, createBank } from "./lib/api";
  import { currencyButtonLabel, currencyChoices, nameTaken, normalizeCurrencyInput, trimBankName } from "./lib/banks";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    banks,
    lastCurrency,
    platform,
    onCreated,
    onCancel,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    banks: { id: number; name: string }[];
    lastCurrency: string;
    platform: Platform;
    onCreated: () => Promise<void>;
    onCancel: () => void;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let step = $state<"name" | "include" | "currency">("name");
  let name = $state("");
  let include = $state(true);
  let typed = $state("");
  let error = $state("");
  let saving = $state(false);

  const choices = $derived(currencyChoices(lastCurrency));
  const dirty = $derived(trimBankName(name) !== "" || step !== "name");
  const nativeMain = $derived(platform.nativeMainButton());

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    if (step === "include") {
      platform.hideMainButton();
      return;
    }
    const label = step === "name" ? t(locale, "bank.continue") : t(locale, "banks.create");
    platform.showMainButton(label, () => {
      void confirm();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  async function confirm() {
    if (saving) {
      return;
    }
    if (step === "name") {
      acceptName();
      return;
    }
    if (step === "currency") {
      await submit(normalizeCurrencyInput(typed));
    }
  }

  function acceptName() {
    const next = trimBankName(name);
    if (next === "") {
      error = t(locale, "bank.invalid_name");
      return;
    }
    if (nameTaken(banks, next)) {
      error = t(locale, "bank.name_taken", { name: next });
      return;
    }
    name = next;
    error = "";
    step = "include";
    platform.haptic("light");
  }

  function pickInclude(value: boolean) {
    include = value;
    error = "";
    step = "currency";
    platform.haptic("light");
  }

  async function submit(currency: string) {
    if (currency === "") {
      error = t(locale, "bank.invalid_currency");
      return;
    }
    saving = true;
    error = "";
    try {
      await createBank(initData, { name, include_in_total: include, currency });
      platform.haptic("medium");
      await onCreated();
    } catch (err) {
      if (err instanceof ApiError && err.code === "bank_name_taken") {
        step = "name";
        error = t(locale, "bank.name_taken", { name });
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_currency") {
        error = t(locale, "bank.invalid_currency");
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_bank_name") {
        step = "name";
        error = t(locale, "bank.invalid_name");
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }

  export function back() {
    if (saving) {
      return;
    }
    if (step === "currency") {
      step = "include";
      error = "";
      return;
    }
    if (step === "include") {
      step = "name";
      error = "";
      return;
    }
    onCancel();
  }
</script>

<section class="form">
  {#if step === "name"}
    <p>{t(locale, "bank.ask_name")}</p>
    <input
      bind:value={name}
      autocomplete="off"
      autocapitalize="words"
      onkeydown={(event) => {
        if (event.key === "Enter") {
          acceptName();
        }
      }}
    />
  {:else if step === "include"}
    <p>{t(locale, "bank.ask_include")}</p>
    <div class="row">
      <button class="choice" type="button" onclick={() => pickInclude(true)}>{t(locale, "common.yes")}</button>
      <button class="choice ghost" type="button" onclick={() => pickInclude(false)}>{t(locale, "common.no")}</button>
    </div>
  {:else}
    <p>{t(locale, "bank.ask_currency")}</p>
    <p class="hint">{t(locale, "bank.currency_hint")}</p>
    <div class="row">
      {#each choices as code (code)}
        <button class="choice" type="button" disabled={saving} onclick={() => submit(code)}>
          {currencyButtonLabel(code)}
        </button>
      {/each}
    </div>
    <input
      bind:value={typed}
      placeholder={t(locale, "bank.currency_placeholder")}
      autocomplete="off"
      autocapitalize="characters"
      onkeydown={(event) => {
        if (event.key === "Enter") {
          void submit(normalizeCurrencyInput(typed));
        }
      }}
    />
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && step !== "include"}
    <button class="choice" type="button" disabled={saving} onclick={() => confirm()}>
      {step === "name" ? t(locale, "bank.continue") : t(locale, "banks.create")}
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

  .row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }

  .choice.ghost {
    background: var(--app-section);
    color: var(--app-text);
    border: 1px solid var(--app-line);
  }
</style>
