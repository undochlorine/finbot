<script lang="ts">
  import Icon from "./Icon.svelte";
  import { ApiError, patchLocale, sendFeedback, type Me } from "./lib/api";
  import { SubmitKey, submitFingerprint } from "./lib/idempotency";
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
  let languageNote = $state("");
  let saving = $state(false);
  let feedbackField = $state<HTMLTextAreaElement | undefined>();
  const localeKey = new SubmitKey();
  const feedbackKey = new SubmitKey();
  const nativeMain = $derived(platform.nativeMainButton());
  const dirty = $derived(body.trim() !== "");
  const plan = $derived(planLine(me, locale));

  $effect(() => {
    onDirty(dirty);
  });

  $effect(() => {
    platform.showMainButton(t(locale, "feedback.send"), () => {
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
    languageNote = "";
    try {
      await patchLocale(initData, next, localeKey.take(submitFingerprint({ locale: next })));
      localeKey.succeed();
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
    languageNote = t(next, "language.set", { language: languageLabel(next) });
  }

  async function submitFeedback() {
    if (saving) {
      return;
    }
    const text = body.trim();
    if (text === "") {
      error = t(locale, "feedback.empty");
      thanks = "";
      feedbackField?.focus();
      return;
    }
    saving = true;
    error = "";
    thanks = "";
    try {
      await sendFeedback(initData, text, feedbackKey.take(submitFingerprint({ body: text })));
      feedbackKey.succeed();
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
  <h2>{t(locale, "settings.plan")}</h2>
  <div class="card">
    <p class="plan">{plan}</p>
  </div>

  <h2>{t(locale, "settings.language")}</h2>
  <div class="list">
    {#each locales as code (code)}
      <button
        class={["lang", locale === code && "active"]}
        type="button"
        disabled={saving}
        onclick={() => pickLanguage(code)}
      >
        {languageLabel(code)}
        {#if locale === code}
          <Icon name="check" size={18} />
        {/if}
      </button>
    {/each}
  </div>
  {#if saving}
    <p class="hint">{t(locale, "common.saving")}</p>
  {/if}
  {#if languageNote !== ""}
    <p class="hint">{languageNote}</p>
  {/if}

  <h2>{t(locale, "settings.feedback")}</h2>
  <p class="hint">{t(locale, "feedback.ask")}</p>
  <textarea
    class="ui-field"
    bind:this={feedbackField}
    bind:value={body}
    aria-label={t(locale, "feedback.ask")}
    disabled={saving}
    rows="4"
    placeholder={t(locale, "feedback.placeholder")}
    onkeydown={(event) => {
      if (event.key === "Enter" && (event.metaKey || event.ctrlKey)) {
        void submitFeedback();
      }
    }}
  ></textarea>
  {#if thanks !== ""}
    <p class="hint">{thanks}</p>
  {/if}
  {#if error !== ""}
    <p class="error">{error}</p>
  {/if}
  {#if !nativeMain}
    <button class="ui-secondary" type="button" disabled={saving} onclick={() => submitFeedback()}>
      {t(locale, "feedback.send")}
    </button>
  {/if}

  <h2>{t(locale, "settings.help")}</h2>
  <p class="hint">{t(locale, "help.body")}</p>
</section>

<style>
  .settings {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  h2 {
    margin: 10px 0 0;
    color: var(--app-hint);
    font-size: 13px;
    font-weight: 650;
    letter-spacing: 0.02em;
  }

  p {
    margin: 0;
    line-height: 1.45;
  }

  .card,
  .list {
    background: var(--app-section);
    border: 1px solid var(--app-line);
    border-radius: var(--app-radius);
    box-shadow: var(--app-shadow);
  }

  .card {
    padding: 14px 16px;
  }

  .plan {
    color: var(--app-text);
  }

  .hint {
    color: var(--app-hint);
  }

  .error {
    color: var(--app-destructive);
  }

  .lang {
    display: flex;
    align-items: center;
    justify-content: space-between;
    width: 100%;
    min-height: 48px;
    border: 0;
    border-bottom: 1px solid var(--app-line);
    padding: 12px 16px;
    background: transparent;
    color: var(--app-text);
    font-weight: 600;
    text-align: left;
  }

  .lang:last-child {
    border-bottom: 0;
  }

  .lang.active {
    color: var(--app-link);
  }

  textarea {
    resize: vertical;
  }
</style>
