import type { Bank, Balance } from "./api";
import { currencyChoices, spendCurrencyButtons } from "./banks";
import { compareCurrency, parseMoney, sortBalances } from "./money";

export type TransferGate = "empty" | "blocked" | "solo" | "ready";

export function transferGate(banks: Bank[]): TransferGate {
  if (banks.length === 0) {
    return "empty";
  }
  if (banks.length === 1 && banks[0].balances.length < 2) {
    return "blocked";
  }
  if (banks.length === 1) {
    return "solo";
  }
  return "ready";
}

export function skipSourceCurrency(balances: { currency: string }[]): string | null {
  if (balances.length === 1) {
    return balances[0].currency;
  }
  return null;
}

export function skipDestCurrency(fromID: number, to: Bank, source: string): string | null {
  if (to.id === fromID) {
    const others = spendCurrencyButtons(to.balances).filter((code) => code !== source);
    if (others.length === 1) {
      return others[0];
    }
    return null;
  }
  if (to.balances.length === 1 && to.balances[0].currency === source) {
    return source;
  }
  return null;
}

export function destCurrencyButtons(
  balances: Balance[],
  source: string,
  last: string,
  sameBank: boolean,
): { existing: string[]; picker: string[] } {
  const shown: string[] = [];
  for (const row of sortBalances(balances)) {
    if (sameBank && row.currency === source) {
      continue;
    }
    shown.push(row.currency);
  }
  if (!sameBank && !shown.includes(source)) {
    shown.push(source);
    shown.sort(compareCurrency);
  }
  const seen = new Set(shown);
  const picker = currencyChoices(last).filter(
    (code) => !seen.has(code) && !(sameBank && code === source),
  );
  return { existing: shown, picker };
}

export function acceptTransferAmount(raw: string): number | null {
  const cents = parseMoney(raw);
  if (cents === null || cents <= 0) {
    return null;
  }
  return cents;
}
