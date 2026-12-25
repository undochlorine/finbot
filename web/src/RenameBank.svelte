<script lang="ts">
  import { untrack } from "svelte";
  import { ApiError, patchBank, type Bank } from "./lib/api";
  import { nameTaken, trimBankName } from "./lib/banks";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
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
    onRenamed: (notice: string) => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let name = $state(untrack(() => bank.name));
  let error = $state("");
  let saving = $state(false);
  const submitKey = new SubmitKey();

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
      error = t(locale, "bank.name_empty");
      return;
    }
    if (nameTaken(banks, next, bank.id)) {
      error = t(locale, "bank.name_taken", { name: next });
      return;
    }
    saving = true;
    error = "";
    try {
      await patchBank(initData, bank.id, { name: next }, submitKey.take(submitFingerprint({ name: next })));
      submitKey.succeed();
      platform.haptic("medium");
      await onRenamed(t(locale, "bank.renamed", { from: bank.name, to: next }));
    } catch (err) {
      if (err instanceof ApiError && err.code === "bank_name_taken") {
        error = t(locale, "bank.name_taken", { name: next });
        return;
      }
      if (err instanceof ApiError && err.code === "invalid_bank_name") {
        error = t(locale, "bank.name_empty");
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="form">
  <p>{t(locale, "bank.rename_ask", { name: bank.name })}</p>
  <input
    class="ui-field"
    bind:value={name}
    aria-label={t(locale, "bank.rename_ask")}
    autocomplete="off"
    autocapitalize="words"
    oninput={() => {
      error = "";
    }}
    onkeydown={(event) => {
      if (event.key === "Enter") {
        void save();
      }
    }}
  />
  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="ui-primary" type="button" disabled={saving} onclick={() => save()}>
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

  .hint {
    color: var(--app-hint);
  }

  .error {
    color: var(--app-destructive);
  }

</style>
