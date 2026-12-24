<script lang="ts">
  import type { Automation } from "./lib/api";
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let {
    locale,
    automations,
    onCreate,
    onOpen,
  }: {
    locale: Locale;
    automations: Automation[];
    onCreate: () => void;
    onOpen: (id: number) => void;
  } = $props();
</script>

{#if automations.length === 0}
  <div class="empty">
    <p>{t(locale, "automations.empty")}</p>
    <button class="next" type="button" onclick={onCreate}>{t(locale, "automations.create")}</button>
  </div>
{:else}
  <button class="create" type="button" onclick={onCreate}>{t(locale, "automations.create")}</button>
  <div class="cards">
    {#each automations as automation (automation.id)}
      <button class="choice" type="button" onclick={() => onOpen(automation.id)}>
        {automation.name}
      </button>
    {/each}
  </div>
{/if}

<style>
  .empty {
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding: 22px 18px;
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .empty p {
    margin: 0;
    color: var(--app-hint);
    line-height: 1.45;
  }

  .next {
    align-self: flex-start;
    border: 0;
    padding: 10px 14px;
    border-radius: 12px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }

  .create {
    display: block;
    width: 100%;
    margin: 0 0 12px;
    border: 0;
    border-radius: 14px;
    padding: 12px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }

  .cards {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-section);
    color: var(--app-text);
    font-weight: 650;
    text-align: left;
    border: 1px solid var(--app-line);
  }
</style>
