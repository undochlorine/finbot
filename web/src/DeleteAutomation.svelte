<script lang="ts">
  import { deleteAutomation, type Automation } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    automation,
    platform,
    onDeleted,
  }: {
    locale: Locale;
    initData: string;
    automation: Automation;
    platform: Platform;
    onDeleted: () => Promise<void>;
  } = $props();

  let error = $state("");
  let saving = $state(false);
  const nativeMain = $derived(platform.nativeMainButton());

  $effect(() => {
    platform.showMainButton(t(locale, "automation.delete"), () => {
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
    saving = true;
    error = "";
    try {
      await deleteAutomation(initData, automation.id);
      platform.haptic("medium");
      await onDeleted();
    } catch {
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }

  export function back() {
    return saving;
  }
</script>

<section class="form">
  <p>{t(locale, "automation.ask_delete", { name: automation.name })}</p>
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="choice danger" type="button" disabled={saving} onclick={() => confirm()}>
      {t(locale, "automation.delete")}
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

  .error {
    color: var(--app-destructive);
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }

  .danger {
    background: var(--app-destructive);
    color: #fff;
  }
</style>
