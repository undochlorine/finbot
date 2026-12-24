<script lang="ts">
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let { locale, onCreate }: { locale: Locale; onCreate: () => void } = $props();
</script>

<div class="empty">
  <p>{t(locale, "banks.empty")}</p>
  <button class="next" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
</div>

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

  p {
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
</style>
