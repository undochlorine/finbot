export const en = {
  "tab.home": "Home",
  "tab.banks": "Banks",
  "tab.automations": "Automations",
  "tab.settings": "Settings",
  "auth.failed": "Could not sign in. Open this app from Telegram.",
  "language.ask": "Choose a language.",
  "language.en": "English",
  "language.ru": "Русский",
  "language.uk": "Українська",
  "language.md": "Moldovenească",
  "language.set": "Language set to {language}.",
  "common.yes": "Yes",
  "common.no": "No",
  "common.cancel": "Cancel",
  "common.confirm": "Confirm",
  "common.back": "Back",
  "common.error": "Something went wrong. Try again.",
} as const;

export type CopyKey = keyof typeof en;
