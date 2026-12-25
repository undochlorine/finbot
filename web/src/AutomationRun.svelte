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
  import { automationBroken, confirmLines, resultLines } from "./lib/automations";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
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
    onDone: (notice?: string) => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let step = $state<"loading" | "confirm" | "done" | "declined" | "error">("loading");
  let lines = $state<PreviewLine[]>([]);
  let results = $state<RunResult[]>([]);
  let error = $state("");
  let saving = $state(false);
  const submitKey = new SubmitKey();

  const nativeMain = $derived(platform.nativeMainButton());
  const dirty = $derived(step === "confirm");
  const previewText = $derived(confirmLines(lines, locale));
  const outcome = $derived(resultLines(results, locale));
  const broken = $derived(automationBroken(automation, banks) || lines.some((line) => line.missing_bank));

  onMount(() => {
    void loadPreview();
  });

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    if (step !== "confirm" || broken) {
      platform.hideMainButton();
      return;
    }
    const label = t(locale, "common.confirm");
    platform.showMainButton(label, () => {
      void confirm();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  async function loadPreview() {
    step = "loading";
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
      await onDone(step === "done" ? t(locale, "automation.ran", { name: automation.name }) : undefined);
      return;
    }
    if (step !== "confirm" || broken) {
      return;
    }
    saving = true;
    error = "";
    try {
      const ran = await runAutomation(
        initData,
        automation.id,
        submitKey.take(submitFingerprint({ id: automation.id })),
      );
      submitKey.succeed();
      results = ran.results;
      platform.haptic("medium");
      await onDone(
        [t(locale, "automation.ran", { name: automation.name }), ...resultLines(ran.results, locale)].join(" "),
      );
      return;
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
    error = "";
    void onDone(t(locale, "automation.run_cancelled"));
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
        return t(locale, "currency.missing", { name: bank.name, currency: step.currency });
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
    <div class="skel" aria-hidden="true">
      <span class="skeleton" style="height: 18px; width: 46%"></span>
      <span class="skeleton" style="height: 52px; width: 100%"></span>
      <span class="skeleton" style="height: 52px; width: 100%"></span>
    </div>
  {:else if step === "confirm"}
    <p>{t(locale, "automation.run_confirm", { name: automation.name })}</p>
    {#each previewText as line, index (index)}
      <p class="line money">{line}</p>
    {/each}
    {#if broken}
      <p class="error">{t(locale, "automation.out_of_date")}</p>
    {:else}
      <div class="confirm-stack">
        <button class="ui-primary" type="button" disabled={saving} onclick={() => confirm()}>
          {t(locale, "common.confirm")}
        </button>
        <button class="ui-secondary" type="button" disabled={saving} onclick={() => decline()}>
          {t(locale, "common.cancel")}
        </button>
      </div>
    {/if}
  {:else if step === "done"}
    <p>{t(locale, "automation.ran", { name: automation.name })}</p>
    {#each outcome as line, index (index)}
      <p class="line money">{line}</p>
    {/each}
  {:else if step === "declined"}
    <p>{t(locale, "automation.run_cancelled")}</p>
  {/if}

  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}

  {#if error !== ""}
    <p class="error">{error}</p>
    {#if step === "error"}
      <button class="ui-secondary" type="button" onclick={() => loadPreview()}>{t(locale, "common.retry")}</button>
    {/if}
  {/if}

  {#if !nativeMain && (step === "done" || step === "declined")}
    <button class="ui-primary" type="button" onclick={() => confirm()}>{t(locale, "bank.done")}</button>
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

  .line {
    padding: 8px 0;
    border-top: 1px solid var(--app-line);
  }

  .confirm-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .skel {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }
</style>
