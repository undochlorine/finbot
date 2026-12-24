export function formatMoney(cents: number, code: string): string {
  const amount = formatCents(cents);
  switch (code.toUpperCase()) {
    case "USD":
      return withSymbol(amount, "$");
    case "EUR":
      return withSymbol(amount, "€");
    default:
      return `${amount} ${code}`;
  }
}

export function compareCurrency(a: string, b: string): number {
  const rank = currencyRank(a) - currencyRank(b);
  if (rank !== 0) {
    return rank;
  }
  return a < b ? -1 : a > b ? 1 : 0;
}

export function sortBalances<T extends { currency: string }>(balances: T[]): T[] {
  return [...balances].sort((left, right) => compareCurrency(left.currency, right.currency));
}

function formatCents(cents: number): string {
  const negative = cents < 0;
  const abs = Math.abs(cents);
  const whole = Math.trunc(abs / 100);
  const frac = abs % 100;
  const out = `${whole}.${frac.toString().padStart(2, "0")}`;
  return negative ? `-${out}` : out;
}

function withSymbol(amount: string, symbol: string): string {
  if (amount.startsWith("-")) {
    return `-${symbol}${amount.slice(1)}`;
  }
  return `${symbol}${amount}`;
}

function currencyRank(code: string): number {
  switch (code) {
    case "USD":
      return 0;
    case "EUR":
      return 1;
    case "USDT":
      return 2;
    default:
      return 3;
  }
}
