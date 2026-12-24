<script lang="ts">
  import type { Automation, Bank } from "./lib/api";
  import { recipeLines } from "./lib/automations";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let {
    locale,
    automation,
    banks,
    onRun,
    onReset,
    onDelete,
  }: {
    locale: Locale;
    automation: Automation;
    banks: Bank[];
    onRun: () => void;
    onReset: () => void;
    onDelete: () => void;
  } = $props();

  const lines = $derived(recipeLines(automation, banks, locale));
</script>

<section class="card">
  <p class="label">{t(locale, "automation.see")}</p>
  <p class="name">{automation.name}</p>
  {#each lines as line, index (index)}
    <p class="line">{line}</p>
  {/each}
</section>
<div class="actions">
  <button class="choice" type="button" onclick={onRun}>{t(locale, "automation.run")}</button>
  <button class="choice" type="button" onclick={onReset}>{t(locale, "automation.reset")}</button>
  <button class="choice danger" type="button" onclick={onDelete}>{t(locale, "automation.delete")}</button>
</div>

<style>
  .card {
    padding: 16px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .label {
    margin: 0 0 8px;
    color: var(--app-hint);
    font-size: 13px;
    font-weight: 600;
  }

  .name,
  .line {
    margin: 0;
    line-height: 1.45;
  }

  .name {
    font-weight: 700;
    margin-bottom: 6px;
  }

  .actions {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 12px;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
    text-align: left;
  }

  .danger {
    background: var(--app-destructive);
    color: #fff;
  }
</style>
