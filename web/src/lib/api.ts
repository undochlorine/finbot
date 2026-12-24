export type Me = {
  locale: string;
  last_currency: string;
  plan: string;
  trial_ends_at: string;
  discount_percent: number | null;
  access: string;
};

export type Balance = {
  currency: string;
  amount_cents: number;
};

export type Bank = {
  id: number;
  name: string;
  include_in_total: boolean;
  balances: Balance[];
};

export type Total = {
  currency: string;
  amount_cents: number;
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;

  constructor(status: number, code: string) {
    super(code);
    this.status = status;
    this.code = code;
  }
}

export async function getMe(initData: string): Promise<Me> {
  return request<Me>("GET", "/v1/me", initData);
}

export async function patchLocale(initData: string, locale: string): Promise<string> {
  const body = await request<{ locale: string }>("PATCH", "/v1/me/locale", initData, { locale }, crypto.randomUUID());
  return body.locale;
}

export async function getBanks(initData: string): Promise<Bank[]> {
  const body = await request<{ banks: Bank[] }>("GET", "/v1/banks", initData);
  return body.banks;
}

export async function getTotals(initData: string): Promise<Total[]> {
  const body = await request<{ totals: Total[] }>("GET", "/v1/totals", initData);
  return body.totals;
}

export async function createBank(
  initData: string,
  input: { name: string; include_in_total: boolean; currency: string },
): Promise<Bank> {
  return request<Bank>("POST", "/v1/banks", initData, input, crypto.randomUUID());
}

export async function patchBank(
  initData: string,
  id: number,
  input: { name?: string; include_in_total?: boolean },
): Promise<Bank> {
  return request<Bank>("PATCH", `/v1/banks/${id}`, initData, input, crypto.randomUUID());
}

export async function deleteBank(initData: string, id: number): Promise<void> {
  await request<void>("DELETE", `/v1/banks/${id}`, initData, undefined, crypto.randomUUID());
}

export async function addMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/add`, initData, input, crypto.randomUUID());
}

export async function spendMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/spend`, initData, input, crypto.randomUUID());
}

export async function setMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/set`, initData, input, crypto.randomUUID());
}

async function request<T>(
  method: string,
  path: string,
  initData: string,
  payload?: unknown,
  idempotencyKey?: string,
): Promise<T> {
  const headers: Record<string, string> = {
    Authorization: `tma ${initData}`,
  };
  if (payload !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  if (idempotencyKey !== undefined) {
    headers["Idempotency-Key"] = idempotencyKey;
  }
  const resp = await fetch(path, {
    method,
    headers,
    body: payload === undefined ? undefined : JSON.stringify(payload),
  });
  if (!resp.ok) {
    let code = "internal";
    try {
      const errBody = (await resp.json()) as { code?: string };
      if (errBody.code) {
        code = errBody.code;
      }
    } catch {
      code = "internal";
    }
    throw new ApiError(resp.status, code);
  }
  if (resp.status === 204) {
    return undefined as T;
  }
  return (await resp.json()) as T;
}
