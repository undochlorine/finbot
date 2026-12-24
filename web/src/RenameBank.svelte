<script lang="ts">
  import { untrack } from "svelte";
  import { ApiError, patchBank, type Bank } from "./lib/api";
  import { nameTaken, trimBankName } from "./lib/banks";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    bank,
    banks,
    platform,
    onRenamed,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    bank: Bank;
    banks: { id: number; name: string }[];
    platform: Platform;
    onRenamed: () => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let name = $state(untrack(() => bank.name));
  let error = $state("");
  let saving = $state(false);

  const dirty = $derived(trimBankName(name) !== bank.name);
  const nativeMain = $derived(platform.nativeMainButton());

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    platform.showMainButton(t(locale, "bank.save"), () => {
      void save();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  async function save() {
    if (saving) {
      return;
    }
    const next = trimBankName(name);
    if (next === "") {
      error = t(locale, "bank.invalid_name");
      return;
    }
    if (nameTaken(banks, next, bank.id)) {
      error = t(locale, "bank.name_taken", { name: next });
      return;
    }
    saving = true;
    error = "";
    try {
      await patchBank(initData, bank.id, { name: next });
      platform.haptic("medium");
      await onRenamed();
    } catch (err) {
      if (err instanceof ApiError && err.code === "bank_name_taken") {
        error = t(locale, "bank.name_taken", { name: next });
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_bank_name") {
        error = t(locale, "bank.invalid_name");
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="form">
  <p>{t(locale, "bank.ask_rename", { name: bank.name })}</p>
  <input
    bind:value={name}
    autocomplete="off"
    autocapitalize="words"
    onkeydown={(event) => {
      if (event.key === "Enter") {
        void save();
      }
    }}
  />
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="choice" type="button" disabled={saving} onclick={() => save()}>
      {t(locale, "bank.save")}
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

  input {
    width: 100%;
    border: 1px solid var(--app-line);
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-section);
    color: var(--app-text);
    font: inherit;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }
</style>
