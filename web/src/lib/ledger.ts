import { getBanks, getTotals, type Bank, type Total } from "./api";
import { compareCurrency, formatMoney, sortBalances } from "./money";

export async function loadLedger(initData: string): Promise<{ banks: Bank[]; totals: Total[] }> {
  const [banks, totals] = await Promise.all([getBanks(initData), getTotals(initData)]);
  return { banks, totals };
}

export function displayTotals(totals: Total[]): Total[] {
  if (totals.length === 0) {
    return [{ currency: "USD", amount_cents: 0 }];
  }
  return [...totals].sort((left, right) => compareCurrency(left.currency, right.currency));
}

export function bankLines(bank: Bank): string[] {
  return sortBalances(bank.balances).map((row) => formatMoney(row.amount_cents, row.currency));
}
