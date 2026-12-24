import { knownLocale, type Locale } from "./locale";
import { en, type CopyKey } from "../locales/en";
import { md } from "../locales/md";
import { ru } from "../locales/ru";
import { uk } from "../locales/uk";

const catalogs: Record<Locale, Record<CopyKey, string>> = { en, ru, uk, md };

export function catalog(locale: string): Record<CopyKey, string> {
  if (knownLocale(locale)) {
    return catalogs[locale];
  }
  return catalogs.en;
}

export function t(locale: string, key: CopyKey, vars: Record<string, string> = {}): string {
  let text = catalog(locale)[key];
  for (const [name, value] of Object.entries(vars)) {
    text = text.replaceAll(`{${name}}`, value);
  }
  return text;
}

export type { CopyKey };
