<script lang="ts">
  import { onMount } from "svelte";
  import {
    ApiError,
    previewAutomation,
    runAutomation,
    type Automation,
    type Bank,
    type PreviewLine,
    type RunResult,
  } from "./lib/api";
  import { confirmLines, resultLines } from "./lib/automations";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    automation,
    banks,
    platform,
    onDone,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    automation: Automation;
    banks: Bank[];
    platform: Platform;
    onDone: () => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let step = $state<"loading" | "confirm" | "done" | "declined" | "error">("loading");
  let lines = $state<PreviewLine[]>([]);
  let results = $state<RunResult[]>([]);
  let error = $state("");
  let saving = $state(false);

  const nativeMain = $derived(platform.nativeMainButton());
  const dirty = $derived(step === "confirm");
  const previewText = $derived(confirmLines(lines, locale));
  const outcome = $derived(resultLines(results, locale));

  onMount(() => {
    void loadPreview();
  });

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    if (step !== "confirm" && step !== "done" && step !== "declined") {
      platform.hideMainButton();
      return;
    }
    const label = step === "confirm" ? t(locale, "common.yes") : t(locale, "bank.done");
    platform.showMainButton(label, () => {
      void confirm();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  async function loadPreview() {
    error = "";
    try {
      const preview = await previewAutomation(initData, automation.id);
      lines = preview.lines;
      step = "confirm";
    } catch (err) {
      step = "error";
      if (err instanceof ApiError && err.code === "rate_unavailable") {
        error = t(locale, "automation.rate_unavailable");
        return;
      }
      if (err instanceof ApiError && err.code === "bank_not_found") {
        error = t(locale, "automation.out_of_date");
        return;
      }
      error = t(locale, "common.error");
    }
  }

  async function confirm() {
    if (saving) {
      return;
    }
    if (step === "done" || step === "declined") {
      await onDone();
      return;
    }
    if (step !== "confirm") {
      return;
    }
    saving = true;
    error = "";
    try {
      const ran = await runAutomation(initData, automation.id);
      results = ran.results;
      step = "done";
      platform.haptic("medium");
    } catch (err) {
      handleRunError(err);
    } finally {
      saving = false;
    }
  }

  function decline() {
    if (saving) {
      return;
    }
    step = "declined";
    error = "";
  }

  function handleRunError(err: unknown) {
    if (err instanceof ApiError && err.code === "rate_unavailable") {
      error = t(locale, "automation.rate_unavailable");
      return;
    }
    if (err instanceof ApiError && err.code === "bank_not_found") {
      error = t(locale, "automation.out_of_date");
      return;
    }
    if (err instanceof ApiError && err.code === "currency_not_in_bank") {
      error = missingSpendCurrency();
      return;
    }
    error = t(locale, "common.error");
  }

  function missingSpendCurrency(): string {
    for (const step of automation.steps) {
      if (step.kind !== "spend") {
        continue;
      }
      const bank = banks.find((item) => item.id === step.bank_id);
      if (!bank) {
        continue;
      }
      if (!bank.balances.some((row) => row.currency === step.currency)) {
        return t(locale, "bank.currency_missing", { name: bank.name, currency: step.currency });
      }
    }
    return t(locale, "common.error");
  }

  export function back() {
    if (saving) {
      return true;
    }
    return false;
  }
</script>

<section class="form">
  {#if step === "loading"}
    <p></p>
  {:else if step === "confirm"}
    <p>{t(locale, "automation.ask_run", { name: automation.name })}</p>
    {#each previewText as line, index (index)}
      <p>{line}</p>
    {/each}
    <div class="row">
      <button class="choice" type="button" disabled={saving} onclick={() => confirm()}>
        {t(locale, "common.yes")}
      </button>
      <button class="choice ghost" type="button" disabled={saving} onclick={() => decline()}>
        {t(locale, "common.no")}
      </button>
    </div>
  {:else if step === "done"}
    <p>{t(locale, "automation.ran", { name: automation.name })}</p>
    {#each outcome as line, index (index)}
      <p>{line}</p>
    {/each}
  {:else if step === "declined"}
    <p>{t(locale, "automation.run_cancelled")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}

  {#if !nativeMain && (step === "done" || step === "declined")}
    <button class="choice" type="button" onclick={() => confirm()}>{t(locale, "bank.done")}</button>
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

  .error {
    color: var(--app-destructive);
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
