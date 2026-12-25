import type { Bank } from "./api";
import { formatMoney, parseMoney } from "./money";

export type MoneyFlow = "add" | "spend" | "set";

export function acceptAmount(flow: MoneyFlow, raw: string): number | null {
  const cents = parseMoney(raw);
  if (cents === null) {
    return null;
  }
  if ((flow === "add" || flow === "spend") && cents < 0) {
    return null;
  }
  return cents;
}

export function successBalance(bank: Bank, currency: string): string {
  const row = bank.balances.find((item) => item.currency === currency);
  return formatMoney(row?.amount_cents ?? 0, currency);
}

export function skipSpendCurrency(balances: { currency: string }[]): string | null {
  if (balances.length === 1) {
    return balances[0].currency;
  }
  return null;
}
