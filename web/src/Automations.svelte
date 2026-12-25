<script lang="ts">
  import Icon from "./Icon.svelte";
  import type { Automation, Bank } from "./lib/api";
  import { automationBroken, recipeLines } from "./lib/automations";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let {
    locale,
    automations,
    banks,
    onCreate,
    onOpen,
    notice = "",
  }: {
    locale: Locale;
    automations: Automation[];
    banks: Bank[];
    onCreate: () => void;
    onOpen: (id: number) => void;
    notice?: string;
  } = $props();
</script>

{#if notice !== ""}
  <p class="notice">{notice}</p>
{/if}
{#if automations.length === 0}
  <div class="empty">
    <h2>{t(locale, "automations.empty_title")}</h2>
    <p>{t(locale, "automations.empty")}</p>
    <button class="ui-primary" type="button" onclick={onCreate}>{t(locale, "automations.create")}</button>
  </div>
{:else}
  <button class="ui-primary create" type="button" onclick={onCreate}>{t(locale, "automations.create")}</button>
  <div class="cards">
    {#each automations as automation (automation.id)}
      <button class="ui-row" type="button" onclick={() => onOpen(automation.id)}>
        <span>
          <strong>{automation.name}</strong>
          <small>
            {recipeLines(automation, banks, locale)[0] ??
              (automation.steps.length === 1
                ? t(locale, "automations.step_one")
                : t(locale, "automations.steps", { count: String(automation.steps.length) }))}
          </small>
          {#if automationBroken(automation, banks)}
            <small class="warn">{t(locale, "automation.broken")}</small>
          {/if}
        </span>
        <Icon name="chevron" size={18} />
      </button>
    {/each}
  </div>
{/if}

<style>
  .empty {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 28px 18px 22px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .empty h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
    letter-spacing: -0.03em;
  }

  .empty p {
    margin: 0 0 8px;
    color: var(--app-hint);
    line-height: 1.45;
  }

  .create {
    margin: 0 0 12px;
  }

  .cards {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .ui-row span {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .ui-row small {
    color: var(--app-hint);
    font-size: 13px;
    font-weight: 560;
  }

  .ui-row small.warn {
    color: var(--app-destructive);
  }

  .notice {
    margin: 0 0 12px;
    color: var(--app-hint);
    line-height: 1.45;
  }
</style>
