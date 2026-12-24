import type { Me } from "./api";
import { t } from "./i18n";

export function planLine(me: Me, locale: string): string {
  const date = me.trial_ends_at.slice(0, 10);
  switch (me.plan) {
    case "paid":
      return t(locale, "settings.plan_paid");
    case "free":
      return t(locale, "settings.plan_free");
    default:
      return t(locale, "settings.plan_trial", { date });
  }
}
