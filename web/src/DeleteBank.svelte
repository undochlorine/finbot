<script lang="ts">
  import { deleteBank, type Bank } from "./lib/api";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";

  let {
    locale,
    initData,
    bank,
    platform,
    onDeleted,
  }: {
    locale: Locale;
    initData: string;
    bank: Bank;
    platform: Platform;
    onDeleted: (notice: string) => Promise<void>;
  } = $props();

  let error = $state("");
  let saving = $state(false);
  const submitKey = new SubmitKey();
  const nativeMain = $derived(platform.nativeMainButton());

  $effect(() => {
    platform.showMainButton(t(locale, "bank.delete"), () => {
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
      await deleteBank(initData, bank.id, submitKey.take(submitFingerprint({ id: bank.id })));
      submitKey.succeed();
      platform.haptic("medium");
      await onDeleted(t(locale, "bank.deleted", { name: bank.name }));
    } catch {
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="form">
  <p>{t(locale, "bank.delete_confirm", { name: bank.name })}</p>
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="ui-danger" type="button" disabled={saving} onclick={() => confirm()}>
      {t(locale, "bank.delete")}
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

</style>
