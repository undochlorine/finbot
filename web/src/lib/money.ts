const centsPerUnit = 100;
const maxFractionDigits = 2;
const maxSafeCents = BigInt(Number.MAX_SAFE_INTEGER);
const minSafeCents = BigInt(Number.MIN_SAFE_INTEGER);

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

export function formatRate(label: string): string {
  const value = Number(label);
  if (!Number.isFinite(value)) {
    return label;
  }
  return value.toFixed(4).replace(/\.?0+$/, "") || "0";
}

export function currencyUnit(code: string): string {
  switch (code.toUpperCase()) {
    case "USD":
      return "$";
    case "EUR":
      return "€";
    default:
      return code;
  }
}

export function parseMoney(raw: string): number | null {
  let s = raw.trim();
  if (s === "") {
    return null;
  }
  let neg = false;
  if (s[0] === "-") {
    neg = true;
    s = s.slice(1);
  } else if (s[0] === "+") {
    s = s.slice(1);
  }
  if (s === "") {
    return null;
  }
  const dot = s.indexOf(".");
  let whole = s;
  let frac = "";
  if (dot >= 0) {
    whole = s.slice(0, dot);
    frac = s.slice(dot + 1);
    if (frac.length === 0 || frac.length > maxFractionDigits || !isDigits(frac) || s.indexOf(".", dot + 1) >= 0) {
      return null;
    }
  }
  if (!isDigits(whole)) {
    return null;
  }
  let fracVal = 0n;
  if (frac !== "") {
    fracVal = BigInt(frac[0]) * 10n;
    if (frac.length === maxFractionDigits) {
      fracVal += BigInt(frac[1]);
    }
  }
  let cents = BigInt(whole) * BigInt(centsPerUnit) + fracVal;
  if (neg) {
    cents = -cents;
  }
  if (cents > maxSafeCents || cents < minSafeCents) {
    return null;
  }
  return Number(cents);
}

function isDigits(s: string): boolean {
  return s !== "" && /^[0-9]+$/.test(s);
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
