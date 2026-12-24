<script lang="ts">
  import { ApiError, patchLocale, sendFeedback, type Me } from "./lib/api";
  import { t } from "./lib/i18n";
  import { locales, type Locale } from "./lib/locale";
  import type { Platform } from "./lib/platform";
  import { planLine } from "./lib/settings";

  let {
    locale,
    initData,
    me,
    platform,
    onLocale,
    onDirty,
  }: {
    locale: Locale;
    initData: string;
    me: Me;
    platform: Platform;
    onLocale: (locale: Locale) => Promise<void>;
    onDirty: (dirty: boolean) => void;
  } = $props();

  let body = $state("");
  let error = $state("");
  let thanks = $state("");
  let saving = $state(false);
  const nativeMain = $derived(platform.nativeMainButton());
  const dirty = $derived(body.trim() !== "");
  const plan = $derived(planLine(me, locale));

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    platform.showMainButton(t(locale, "settings.send"), () => {
      void submitFeedback();
    });
    return () => {
      platform.hideMainButton();
    };
  });

  export function back() {
    return saving;
  }

  function languageLabel(code: Locale): string {
    switch (code) {
      case "en":
        return t(locale, "language.en");
      case "ru":
        return t(locale, "language.ru");
      case "uk":
        return t(locale, "language.uk");
      case "md":
        return t(locale, "language.md");
    }
  }

  async function pickLanguage(next: Locale) {
    if (saving) {
      return;
    }
    saving = true;
    error = "";
    thanks = "";
    try {
      await patchLocale(initData, next);
    } catch {
      error = t(locale, "common.error");
      saving = false;
      return;
    }
    platform.haptic("medium");
    try {
      await onLocale(next);
    } catch {
      // Locale is already stored. Catalogs reload from the PATCH result.
    } finally {
      saving = false;
    }
  }

  async function submitFeedback() {
    if (saving) {
      return;
    }
    const text = body.trim();
    if (text === "") {
      error = "";
      thanks = "";
      return;
    }
    saving = true;
    error = "";
    thanks = "";
    try {
      await sendFeedback(initData, text);
      platform.haptic("medium");
      body = "";
      thanks = t(locale, "feedback.thanks");
    } catch (err) {
      if (err instanceof ApiError && err.code === "feedback_unavailable") {
        error = t(locale, "feedback.unavailable");
        return;
      }
      error = t(locale, "common.error");
    } finally {
      saving = false;
    }
  }
</script>

<section class="settings">
  <p class="plan">{plan}</p>

  <h2>{t(locale, "settings.language")}</h2>
  <div class="langs">
    {#each locales as code (code)}
      <button
        class={["choice", locale === code && "active"]}
        type="button"
        disabled={saving}
        onclick={() => pickLanguage(code)}
      >
        {languageLabel(code)}
      </button>
    {/each}
  </div>

  <h2>{t(locale, "settings.feedback")}</h2>
  <p>{t(locale, "feedback.ask")}</p>
  <textarea
    bind:value={body}
    disabled={saving}
    rows="4"
    onkeydown={(event) => {
      if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
        void submitFeedback();
      }
    }}
  ></textarea>
  {#if thanks !== ""}
    <p>{thanks}</p>
  {/if}
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="choice" type="button" disabled={saving} onclick={() => submitFeedback()}>
      {t(locale, "settings.send")}
    </button>
  {/if}

  <h2>{t(locale, "settings.help")}</h2>
  <p>{t(locale, "settings.help_body")}</p>
</section>

<style>
  .settings {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  h2 {
    margin: 8px 0 0;
    font-size: 16px;
    font-weight: 680;
  }

  p {
    margin: 0;
    line-height: 1.45;
  }

  .plan {
    color: var(--app-text);
  }

  .error {
    color: var(--app-destructive);
  }

  .langs {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  textarea {
    width: 100%;
    border: 1px solid var(--app-line);
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-section);
    color: var(--app-text);
    font: inherit;
    resize: vertical;
  }

  .choice {
    border: 0;
    border-radius: 14px;
    padding: 14px 16px;
    background: var(--app-button);
    color: var(--app-button-text);
    text-align: left;
    font-weight: 650;
  }

  .choice.active {
    outline: 2px solid var(--app-link);
  }
</style>
