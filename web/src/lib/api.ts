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
  readonly destCents?: number;
  readonly rateLabel?: string;

  constructor(status: number, code: string, destCents?: number, rateLabel?: string) {
    super(code);
    this.status = status;
    this.code = code;
    this.destCents = destCents;
    this.rateLabel = rateLabel;
  }
}

export type TransferInput = {
  from_bank_id: number;
  from_currency: string;
  to_bank_id: number;
  to_currency: string;
  amount_cents: number;
  confirmed_dest_cents?: number;
};

export type Quote = {
  dest_cents: number;
  rate_label: string;
};

export type TransferResult = {
  from: Bank;
  to: Bank;
};

export type AutomationKind = "add" | "spend" | "fill";

export type AutomationStep = {
  position?: number;
  kind: AutomationKind;
  bank_id: number;
  currency: string;
  amount_cents: number;
};

export type Automation = {
  id: number;
  name: string;
  steps: AutomationStep[];
};

export type PreviewLine = {
  kind: AutomationKind;
  bank_id: number;
  bank_name: string;
  missing_bank: boolean;
  currency: string;
  amount_cents: number;
  balance_cents: number;
  shortfall_cents?: number;
};

export type AutomationPreview = {
  id: number;
  name: string;
  lines: PreviewLine[];
};

export type RunResult = {
  kind: AutomationKind;
  bank_name: string;
  currency: string;
  amount_cents: number;
  before_cents: number;
  after_cents: number;
};

export type AutomationRun = {
  automation: Automation;
  results: RunResult[];
};

export async function getMe(initData: string): Promise<Me> {
  return request<Me>("GET", "/v1/me", initData);
}

export async function patchLocale(initData: string, locale: string, idempotencyKey: string): Promise<string> {
  const body = await request<{ locale: string }>("PATCH", "/v1/me/locale", initData, { locale }, idempotencyKey);
  return body.locale;
}

export async function sendFeedback(initData: string, body: string, idempotencyKey: string): Promise<void> {
  await request<{ status: string }>("POST", "/v1/feedback", initData, { body }, idempotencyKey);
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
  idempotencyKey: string,
): Promise<Bank> {
  return request<Bank>("POST", "/v1/banks", initData, input, idempotencyKey);
}

export async function patchBank(
  initData: string,
  id: number,
  input: { name?: string; include_in_total?: boolean },
  idempotencyKey: string,
): Promise<Bank> {
  return request<Bank>("PATCH", `/v1/banks/${id}`, initData, input, idempotencyKey);
}

export async function deleteBank(initData: string, id: number, idempotencyKey: string): Promise<void> {
  await request<void>("DELETE", `/v1/banks/${id}`, initData, undefined, idempotencyKey);
}

export async function addMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
  idempotencyKey: string,
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/add`, initData, input, idempotencyKey);
}

export async function spendMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
  idempotencyKey: string,
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/spend`, initData, input, idempotencyKey);
}

export async function setMoney(
  initData: string,
  id: number,
  input: { currency: string; amount_cents: number },
  idempotencyKey: string,
): Promise<Bank> {
  return request<Bank>("POST", `/v1/banks/${id}/set`, initData, input, idempotencyKey);
}

export async function quoteTransfer(initData: string, input: TransferInput): Promise<Quote> {
  return request<Quote>("POST", "/v1/transfers/quote", initData, {
    from_bank_id: input.from_bank_id,
    from_currency: input.from_currency,
    to_bank_id: input.to_bank_id,
    to_currency: input.to_currency,
    amount_cents: input.amount_cents,
  });
}

export async function getAutomations(initData: string): Promise<Automation[]> {
  const body = await request<{ automations: Automation[] }>("GET", "/v1/automations", initData);
  return body.automations;
}

export async function getAutomation(initData: string, id: number): Promise<Automation> {
  return request<Automation>("GET", `/v1/automations/${id}`, initData);
}

export async function createAutomation(
  initData: string,
  input: { name: string; steps: AutomationStep[] },
  idempotencyKey: string,
): Promise<Automation> {
  return request<Automation>(
    "POST",
    "/v1/automations",
    initData,
    {
      name: input.name,
      steps: input.steps.map(stepPayload),
    },
    idempotencyKey,
  );
}

export async function resetAutomation(
  initData: string,
  id: number,
  steps: AutomationStep[],
  idempotencyKey: string,
): Promise<Automation> {
  return request<Automation>(
    "POST",
    `/v1/automations/${id}/reset`,
    initData,
    { steps: steps.map(stepPayload) },
    idempotencyKey,
  );
}

export async function deleteAutomation(initData: string, id: number, idempotencyKey: string): Promise<void> {
  await request<void>("DELETE", `/v1/automations/${id}`, initData, undefined, idempotencyKey);
}

export async function previewAutomation(initData: string, id: number): Promise<AutomationPreview> {
  return request<AutomationPreview>("POST", `/v1/automations/${id}/preview`, initData);
}

export async function runAutomation(initData: string, id: number, idempotencyKey: string): Promise<AutomationRun> {
  return request<AutomationRun>(
    "POST",
    `/v1/automations/${id}/run`,
    initData,
    undefined,
    idempotencyKey,
  );
}

function stepPayload(step: AutomationStep): AutomationStep {
  return {
    kind: step.kind,
    bank_id: step.bank_id,
    currency: step.currency,
    amount_cents: step.amount_cents,
  };
}

export async function transferMoney(
  initData: string,
  input: TransferInput,
  idempotencyKey: string,
): Promise<TransferResult> {
  const body: TransferInput = {
    from_bank_id: input.from_bank_id,
    from_currency: input.from_currency,
    to_bank_id: input.to_bank_id,
    to_currency: input.to_currency,
    amount_cents: input.amount_cents,
  };
  if (input.confirmed_dest_cents !== undefined) {
    body.confirmed_dest_cents = input.confirmed_dest_cents;
  }
  return request<TransferResult>("POST", "/v1/transfers", initData, body, idempotencyKey);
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
    let destCents: number | undefined;
    let rateLabel: string | undefined;
    try {
      const errBody = (await resp.json()) as {
        code?: string;
        dest_cents?: number;
        rate_label?: string;
      };
      if (errBody.code) {
        code = errBody.code;
      }
      if (typeof errBody.dest_cents === "number") {
        destCents = errBody.dest_cents;
      }
      if (errBody.rate_label) {
        rateLabel = errBody.rate_label;
      }
    } catch {
      code = "internal";
    }
    throw new ApiError(resp.status, code, destCents, rateLabel);
  }
  if (resp.status === 204) {
    return undefined as T;
  }
  return (await resp.json()) as T;
}
