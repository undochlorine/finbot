import type { Automation, AutomationKind, AutomationStep, Bank, PreviewLine } from "./api";
import { t } from "./i18n";
import { formatMoney, parseMoney } from "./money";

export function automationNameTaken(
  automations: { id: number; name: string }[],
  name: string,
): boolean {
  const want = name.trim().toLowerCase();
  if (want === "") {
    return false;
  }
  return automations.some((item) => item.name.trim().toLowerCase() === want);
}

export function acceptAutomationAmount(_kind: AutomationKind, raw: string): number | null {
  const cents = parseMoney(raw);
  if (cents === null || cents < 0) {
    return null;
  }
  return cents;
}

export function skipAutomationSpendCurrency(
  kind: AutomationKind,
  balances: { currency: string }[],
): string | null {
  if (kind === "spend" && balances.length === 1) {
    return balances[0].currency;
  }
  return null;
}

export function automationBroken(automation: Automation, banks: Bank[]): boolean {
  return automation.steps.some((step) => banks.every((bank) => bank.id !== step.bank_id));
}

export function recipeLines(automation: Automation, banks: Bank[], locale: string): string[] {
  return automation.steps.map((step) => recipeLine(step, banks, locale));
}

export function draftLines(
  name: string,
  steps: { kind: AutomationKind; bankName: string; currency: string; amount_cents: number }[],
  locale: string,
): string[] {
  const lines = [name];
  for (const step of steps) {
    lines.push(formatRecipeLine(step.kind, step.bankName, step.amount_cents, step.currency, locale));
  }
  return lines;
}

export function confirmLines(lines: PreviewLine[], locale: string): string[] {
  return lines.map((line) => {
    const bankName = line.missing_bank || line.bank_name === ""
      ? t(locale, "automation.missing_bank")
      : line.bank_name;
    const balance = formatMoney(line.balance_cents, line.currency);
    const amount = formatMoney(line.amount_cents, line.currency);
    switch (line.kind) {
      case "spend":
        return t(locale, "automation.confirm_spend", { name: bankName, balance, amount });
      case "fill":
        if (line.missing_bank || line.shortfall_cents === undefined) {
          return t(locale, "automation.line_fill", { name: bankName, amount });
        }
        return t(locale, "automation.confirm_fill", {
          name: bankName,
          balance,
          cap: amount,
          shortfall: formatMoney(line.shortfall_cents, line.currency),
        });
      default:
        return t(locale, "automation.confirm_add", { name: bankName, balance, amount });
    }
  });
}

export function resultLines(
  results: { bank_name: string; currency: string; before_cents: number; after_cents: number }[],
  locale: string,
): string[] {
  return results.map((row) =>
    t(locale, "automation.result_line", {
      name: row.bank_name,
      before: formatMoney(row.before_cents, row.currency),
      after: formatMoney(row.after_cents, row.currency),
    }),
  );
}

function recipeLine(step: AutomationStep, banks: Bank[], locale: string): string {
  const bank = banks.find((item) => item.id === step.bank_id);
  const bankName = bank?.name ?? t(locale, "automation.missing_bank");
  return formatRecipeLine(step.kind, bankName, step.amount_cents, step.currency, locale);
}

function formatRecipeLine(
  kind: AutomationKind,
  bankName: string,
  amountCents: number,
  currency: string,
  locale: string,
): string {
  const amount = formatMoney(amountCents, currency);
  switch (kind) {
    case "spend":
      return t(locale, "automation.line_spend", { name: bankName, amount });
    case "fill":
      return t(locale, "automation.line_fill", { name: bankName, amount });
    default:
      return t(locale, "automation.line_add", { name: bankName, amount });
  }
}
