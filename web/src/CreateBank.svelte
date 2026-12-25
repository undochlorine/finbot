<script lang="ts">
  import { ApiError, createBank } from "./lib/api";
  import { currencyButtonLabel, currencyChoices, nameTaken, normalizeCurrencyInput, trimBankName } from "./lib/banks";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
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
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    banks: { id: number; name: string }[];
    lastCurrency: string;
    platform: Platform;
    onCreated: (notice: string) => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let step = $state<"name" | "include" | "currency">("name");
  let name = $state("");
  let include = $state(true);
  let typed = $state("");
  let error = $state("");
  let saving = $state(false);
  const submitKey = new SubmitKey();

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
      error = t(locale, "bank.name_empty");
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
      error = t(locale, "currency.invalid");
      return;
    }
    saving = true;
    error = "";
    try {
      await createBank(
        initData,
        { name, include_in_total: include, currency },
        submitKey.take(submitFingerprint({ name, include, currency })),
      );
      submitKey.succeed();
      platform.haptic("medium");
      await onCreated(
        t(locale, include ? "bank.created_included" : "bank.created_excluded", {
          name,
          currency,
        }),
      );
    } catch (err) {
      if (err instanceof ApiError && err.code === "bank_name_taken") {
        step = "name";
        error = t(locale, "bank.name_taken", { name });
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_currency") {
        error = t(locale, "currency.invalid");
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_bank_name") {
        step = "name";
        error = t(locale, "bank.name_empty");
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }

  export function back() {
    if (saving) {
      return true;
    }
    if (step === "currency") {
      step = "include";
      error = "";
      return true;
    }
    if (step === "include") {
      step = "name";
      error = "";
      return true;
    }
    return false;
  }
</script>

<section class="form">
  {#if step === "name"}
    <p>{t(locale, "bank.create_name")}</p>
    <input
      class="ui-field"
      bind:value={name}
      aria-label={t(locale, "bank.create_name")}
      placeholder={t(locale, "bank.create_name")}
      autocomplete="off"
      autocapitalize="words"
      oninput={() => {
        error = "";
      }}
      onkeydown={(event) => {
        if (event.key === "Enter") {
          acceptName();
        }
      }}
    />
  {:else if step === "include"}
    <p>{t(locale, "bank.create_include")}</p>
    <div class="confirm-stack">
      <button class="ui-primary" type="button" onclick={() => pickInclude(true)}>{t(locale, "common.yes")}</button>
      <button class="ui-secondary" type="button" onclick={() => pickInclude(false)}>{t(locale, "common.no")}</button>
    </div>
  {:else}
    <p>{t(locale, "currency.ask")}</p>
    <p class="hint">{t(locale, "bank.currency_hint")}</p>
    <div class="chip-grid">
      {#each choices as code (code)}
        <button class="ui-chip" type="button" disabled={saving} onclick={() => submit(code)}>
          {currencyButtonLabel(code)}
        </button>
      {/each}
    </div>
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
          void submit(normalizeCurrencyInput(typed));
        }
      }}
    />
  {/if}

  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && step !== "include"}
    <button class="ui-primary" type="button" disabled={saving} onclick={() => confirm()}>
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

  .confirm-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
</style>
