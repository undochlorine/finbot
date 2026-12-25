<script lang="ts">
  import type { Automation, Bank } from "./lib/api";
  import { automationBroken, recipeLines } from "./lib/automations";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let {
    locale,
    automation,
    banks,
    onRun,
    onReset,
    onDelete,
    flash = "",
  }: {
    locale: Locale;
    automation: Automation;
    banks: Bank[];
    onRun: () => void;
    onReset: () => void;
    onDelete: () => void;
    flash?: string;
  } = $props();

  const lines = $derived(recipeLines(automation, banks, locale));
  const broken = $derived(automationBroken(automation, banks));
</script>

{#if flash !== ""}
  <p class="flash">{flash}</p>
{/if}
<section class="card">
  {#each lines as line, index (index)}
    <p class="line money">{line}</p>
  {/each}
</section>
{#if broken}
  <p class="warn">{t(locale, "automation.out_of_date")}</p>
{/if}
<div class="actions">
  <button class="ui-primary" type="button" disabled={broken} onclick={onRun}>{t(locale, "automation.run")}</button>
  <button class="ui-secondary" type="button" onclick={onReset}>{t(locale, "automation.reset")}</button>
  <button class="ui-danger" type="button" onclick={onDelete}>{t(locale, "automation.delete")}</button>
</div>

<style>
  .card {
    padding: 16px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .line {
    margin: 0;
    padding: 8px 0;
    border-top: 1px solid var(--app-line);
    line-height: 1.45;
  }

  .line:first-child {
    border-top: 0;
    padding-top: 0;
  }

  .warn {
    margin: 12px 0 0;
    color: var(--app-destructive);
    line-height: 1.45;
  }

  .flash {
    margin: 0 0 12px;
    color: var(--app-hint);
    line-height: 1.45;
  }

  .actions {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 12px;
  }
</style>
