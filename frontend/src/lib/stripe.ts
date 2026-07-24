import { apiFetch, apiGet, readApiError } from "./api";

export type BillingInterval = "monthly" | "yearly";

export type StripePriceInfo = {
  priceId: string;
  unitAmount: number;
  currency: string;
  interval: string;
  intervalCount: number;
  productName?: string;
};

export type StripeConfig = {
  publishableKey: string;
  billingOptions: BillingInterval[];
  prices?: Partial<Record<BillingInterval, StripePriceInfo>>;
};

export function billingOptionsFromConfig(
  config: StripeConfig,
): BillingInterval[] {
  const fromServer = (config.billingOptions ?? []).filter(
    (x): x is BillingInterval => x === "monthly" || x === "yearly",
  );
  if (fromServer.length > 0) {
    return fromServer;
  }
  const fromPrices = Object.keys(config.prices ?? {}).filter(
    (x): x is BillingInterval => x === "monthly" || x === "yearly",
  );
  return fromPrices;
}

export function hasUsablePrice(
  config: StripeConfig | null,
  interval: BillingInterval,
): boolean {
  if (!config) {
    return false;
  }
  const price = config.prices?.[interval];
  return price != null && price.unitAmount > 0 && price.priceId !== "";
}

export function catalogAvailable(config: StripeConfig | null): boolean {
  if (!config) {
    return false;
  }
  return billingOptionsFromConfig(config).some((interval) =>
    hasUsablePrice(config, interval),
  );
}

export function yearlySavingsPercent(
  monthly: StripePriceInfo,
  yearly: StripePriceInfo,
): number | null {
  if (monthly.unitAmount <= 0) {
    return null;
  }
  const monthlyEquivalent = yearly.unitAmount / 12;
  const savings = (1 - monthlyEquivalent / monthly.unitAmount) * 100;
  if (!Number.isFinite(savings) || savings <= 0) {
    return null;
  }
  return Math.round(savings);
}

export async function fetchStripeConfig(): Promise<StripeConfig> {
  const res = await apiGet("/stripe/config");
  if (!res.ok) {
    throw new Error(await readApiError(res, "Failed to load pricing"));
  }
  return (await res.json()) as StripeConfig;
}

export async function createCheckoutSession(
  billing: BillingInterval,
): Promise<string> {
  const res = await apiFetch("/stripe/create-checkout-session", {
    method: "POST",
    body: JSON.stringify({ billing }),
  });
  if (!res.ok) {
    throw new Error(await readApiError(res, "Failed to start checkout"));
  }
  const data = (await res.json()) as { url: string };
  return data.url;
}

export async function createPortalSession(): Promise<string> {
  const res = await apiFetch("/stripe/create-portal-session", {
    method: "POST",
  });
  if (!res.ok) {
    throw new Error(await readApiError(res, "Failed to open billing portal"));
  }
  const data = (await res.json()) as { url: string };
  return data.url;
}

export async function syncSubscription(): Promise<{
  synced: boolean;
  status?: string;
}> {
  const res = await apiFetch("/stripe/sync-subscription", { method: "POST" });
  if (!res.ok) {
    throw new Error(await readApiError(res, "Failed to sync subscription"));
  }
  return (await res.json()) as { synced: boolean; status?: string };
}
