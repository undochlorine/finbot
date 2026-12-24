import { sortBalances } from "./money";

const pickerCodes = ["EUR", "USD", "USDT"] as const;

export function trimBankName(name: string): string {
  return name.trim();
}

export function nameTaken(
  banks: { id: number; name: string }[],
  name: string,
  exceptID?: number,
): boolean {
  const want = trimBankName(name).toLowerCase();
  if (want === "") {
    return false;
  }
  return banks.some((bank) => bank.id !== exceptID && bank.name.trim().toLowerCase() === want);
}

export function currencyChoices(last: string): string[] {
  const codes: string[] = [...pickerCodes];
  const extra = normalizeCurrencyInput(last);
  if (extra === "" || codes.includes(extra)) {
    return codes;
  }
  return [...codes, extra];
}

export function normalizeCurrencyInput(raw: string): string {
  const code = raw.trim().toUpperCase();
  if (code === "USDT") {
    return "USDT";
  }
  if (!/^[A-Z]{3}$/.test(code)) {
    return "";
  }
  if (isoCurrencies().has(code)) {
    return code;
  }
  return "";
}

export function addCurrencyButtons(
  balances: { currency: string }[],
  last: string,
): { existing: string[]; picker: string[] } {
  const existing = sortBalances(balances).map((row) => row.currency);
  const shown = new Set(existing);
  const picker = currencyChoices(last).filter((code) => !shown.has(code));
  return { existing, picker };
}

export function spendCurrencyButtons(balances: { currency: string }[]): string[] {
  return sortBalances(balances).map((row) => row.currency);
}

export function currencyButtonLabel(code: string): string {
  switch (code) {
    case "EUR":
      return "€";
    case "USD":
      return "$";
    default:
      return code;
  }
}

function isoCurrencies(): Set<string> {
  try {
    return new Set(Intl.supportedValuesOf("currency"));
  } catch {
    return new Set();
  }
}
