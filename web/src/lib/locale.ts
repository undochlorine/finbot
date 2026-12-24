export const locales = ["en", "ru", "uk", "md"] as const;

export type Locale = (typeof locales)[number];

export function knownLocale(value: string): value is Locale {
  return (locales as readonly string[]).includes(value);
}
