<script lang="ts">
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let { locale }: { locale: Locale } = $props();
</script>

<div class="empty">
  <p>{t(locale, "banks.empty")}</p>
  <p class="next">{t(locale, "banks.create")}</p>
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
    padding: 10px 14px;
    border-radius: 12px;
    background: var(--app-button);
    color: var(--app-button-text);
    font-weight: 650;
  }
</style>
