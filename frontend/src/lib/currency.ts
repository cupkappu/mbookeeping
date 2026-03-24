export type NumberLike = unknown;
export interface CurrencyOption {
  label: string;
  value: string;
}

export const COMMON_CURRENCY_CODES: string[] = [
  'HKD', 'USD', 'EUR', 'GBP', 'JPY', 'CNY', 'AUD', 'CAD', 'CHF', 'SGD', 'NZD',
  'SEK', 'NOK', 'DKK', 'KRW', 'INR', 'THB', 'MYR', 'IDR', 'PHP', 'VND', 'TWD',
  'MOP', 'AED', 'SAR', 'QAR', 'KWD', 'BHD', 'ZAR', 'MXN', 'BRL', 'ARS', 'CLP',
  'COP', 'TRY', 'PLN', 'CZK', 'HUF', 'RON', 'ILS', 'RUB',
];

export function normalizeCurrency(code?: string | null): string {
  const value = (code || "").trim().toUpperCase();
  if (value.length === 3) {
    return value;
  }
  return "HKD";
}

export function toDecimalNumber(value: NumberLike): number {
  if (typeof value === "number") {
    return Number.isFinite(value) ? value : 0;
  }

  if (typeof value === "string") {
    const normalized = value.trim();
    if (!normalized) {
      return 0;
    }

    const parsed = Number(normalized);
    return Number.isFinite(parsed) ? parsed : 0;
  }

  return 0;
}

function formatNumber(value: number): string {
  return new Intl.NumberFormat(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

export function formatMoney(amount: NumberLike, currency: string): string {
  return `${formatNumber(toDecimalNumber(amount))} ${normalizeCurrency(currency)}`;
}

export function formatDualAmount(
  originalAmount: NumberLike,
  originalCurrency: string,
  preferredCurrency: string,
  convertedAmount?: NumberLike
): string {
  const src = normalizeCurrency(originalCurrency);
  const dst = normalizeCurrency(preferredCurrency);
  const converted = convertedAmount === undefined ? undefined : toDecimalNumber(convertedAmount);

  if (src === dst || converted === undefined) {
    return formatMoney(originalAmount, src);
  }

  return `${formatMoney(originalAmount, src)} (≈ ${formatMoney(converted, dst)})`;
}

export function extractCurrenciesFromPairs(pairs: string[]): string[] {
  const currencies = new Set<string>();

  for (const pair of pairs) {
    const [base, quote] = pair.split('/').map((part) => normalizeCurrency(part));
    if (base) {
      currencies.add(base);
    }
    if (quote) {
      currencies.add(quote);
    }
  }

  return Array.from(currencies).sort();
}

export function buildCurrencyOptions(codes: Array<string | null | undefined>, extras: string[] = []): CurrencyOption[] {
  const currencies = new Set<string>();

  for (const code of [...codes, ...extras]) {
    const normalized = typeof code === 'string' && code.trim() ? normalizeCurrency(code) : '';
    if (normalized) {
      currencies.add(normalized);
    }
  }

  return Array.from(currencies)
    .sort()
    .map((currency) => ({
      label: currency,
      value: currency,
    }));
}
