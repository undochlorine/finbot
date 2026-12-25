<script lang="ts">
  import { t } from "./lib/i18n";
  import type { Locale } from "./lib/locale";

  let { locale, onCreate }: { locale: Locale; onCreate: () => void } = $props();
</script>

<div class="empty">
  <h2>{t(locale, "banks.empty_title")}</h2>
  <p>{t(locale, "banks.empty")}</p>
  <button class="ui-primary" type="button" onclick={onCreate}>{t(locale, "banks.create")}</button>
</div>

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

  h2 {
    margin: 0;
    font-size: 20px;
    font-weight: 700;
    letter-spacing: -0.03em;
  }

  p {
    margin: 0 0 8px;
    color: var(--app-hint);
    line-height: 1.45;
  }
</style>
