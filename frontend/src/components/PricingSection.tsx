import { Link } from "react-router-dom";
import { useEffect, useMemo, useState } from "react";
import { useStripeCatalog } from "../context/StripeCatalogContext";
import { formatMoney } from "../lib/formatMoney";
import {
  billingOptionsFromConfig,
  catalogAvailable,
  hasUsablePrice,
  yearlySavingsPercent,
  type BillingInterval,
} from "../lib/stripe";
import { BillingIntervalToggle } from "./billing/BillingIntervalToggle";
import { PricingSkeleton } from "./billing/PricingSkeleton";

type PricingSectionProps = {
  mode: "marketing" | "billing";
  interval?: BillingInterval;
  onIntervalChange?: (interval: BillingInterval) => void;
};

function defaultInterval(
  options: BillingInterval[],
  preferred?: BillingInterval,
): BillingInterval {
  if (preferred && options.includes(preferred)) {
    return preferred;
  }
  return options[0] ?? "monthly";
}

export function PricingSection({
  mode,
  interval: controlledInterval,
  onIntervalChange,
}: PricingSectionProps) {
  const { config, loading, error, retry } = useStripeCatalog();
  const [internalInterval, setInternalInterval] =
    useState<BillingInterval>("monthly");

  const options = useMemo(
    () => (config ? billingOptionsFromConfig(config) : []),
    [config],
  );

  const interval = controlledInterval ?? internalInterval;

  useEffect(() => {
    if (options.length === 0) {
      return;
    }
    const next = defaultInterval(options, interval);
    if (next !== interval) {
      if (onIntervalChange) {
        onIntervalChange(next);
      } else {
        setInternalInterval(next);
      }
    }
  }, [options, interval, onIntervalChange]);

  function handleIntervalChange(next: BillingInterval) {
    if (onIntervalChange) {
      onIntervalChange(next);
    } else {
      setInternalInterval(next);
    }
  }

  const monthlyPrice = config?.prices?.monthly;
  const yearlyPrice = config?.prices?.yearly;
  const savingsPercent =
    monthlyPrice && yearlyPrice
      ? yearlySavingsPercent(monthlyPrice, yearlyPrice)
      : null;

  const selectedPrice = config?.prices?.[interval];
  const showCatalog = !loading && catalogAvailable(config);
  const unavailable = !loading && !catalogAvailable(config);

  return (
    <section
      id={mode === "marketing" ? "pricing" : undefined}
      className="rounded-xl border border-border bg-surface p-6 shadow-sm"
    >
      <h2 className="text-lg font-semibold text-text">
        {mode === "marketing" ? "Pricing" : "Your plan"}
      </h2>

      {loading ? (
        <div className="mt-6">
          <PricingSkeleton />
        </div>
      ) : null}

      {unavailable ? (
        <div className="mt-4 rounded-lg border border-border bg-surface-muted p-4">
          <p className="text-sm text-text-secondary">
            {error ?? "Pricing unavailable"}
          </p>
          <button
            type="button"
            onClick={retry}
            className="mt-3 text-sm font-medium text-brand-600 underline-offset-2 hover:underline"
          >
            Retry
          </button>
        </div>
      ) : null}

      {showCatalog ? (
        <div className="mt-6 space-y-6">
          <BillingIntervalToggle
            value={interval}
            options={options}
            onChange={handleIntervalChange}
            savingsPercent={savingsPercent}
          />

          {mode === "marketing" ? (
            <div className="grid gap-4 sm:grid-cols-2">
              {options.map((option) => {
                const price = config?.prices?.[option];
                if (!price || !hasUsablePrice(config, option)) {
                  return null;
                }
                const isSelected = option === interval;
                return (
                  <div
                    key={option}
                    className={`rounded-lg border p-4 transition ${
                      isSelected
                        ? "border-brand-600 bg-surface-muted"
                        : "border-border bg-surface-muted"
                    }`}
                  >
                    <p className="text-sm font-medium capitalize text-text-secondary">
                      {option}
                    </p>
                    <p className="mt-2 text-3xl font-bold text-text">
                      {formatMoney(price.unitAmount, price.currency)}
                      <span className="text-base font-normal text-text-muted">
                        /{option === "yearly" ? "year" : "month"}
                      </span>
                    </p>
                    {price.productName ? (
                      <p className="mt-2 text-sm text-text-muted">
                        {price.productName}
                      </p>
                    ) : null}
                  </div>
                );
              })}
            </div>
          ) : (
            <div className="rounded-lg border border-border bg-surface-muted p-4">
              {selectedPrice && hasUsablePrice(config, interval) ? (
                <>
                  <p className="text-sm font-medium capitalize text-text-secondary">
                    {interval}
                  </p>
                  <p className="mt-2 text-3xl font-bold text-text">
                    {formatMoney(
                      selectedPrice.unitAmount,
                      selectedPrice.currency,
                    )}
                    <span className="text-base font-normal text-text-muted">
                      /{interval === "yearly" ? "year" : "month"}
                    </span>
                  </p>
                  {selectedPrice.productName ? (
                    <p className="mt-2 text-sm text-text-muted">
                      {selectedPrice.productName}
                    </p>
                  ) : null}
                </>
              ) : (
                <p className="text-sm text-text-muted">
                  No price available for this interval.
                </p>
              )}
            </div>
          )}

          {mode === "marketing" ? (
            <div className="flex flex-wrap gap-3">
              <Link
                to="/login"
                className={`rounded-md px-5 py-2.5 text-sm font-semibold shadow-sm transition ${
                  showCatalog
                    ? "bg-brand-600 text-text-on-brand hover:bg-brand-700"
                    : "pointer-events-none bg-border text-text-muted"
                }`}
                aria-disabled={!showCatalog}
                tabIndex={showCatalog ? 0 : -1}
              >
                Get started
              </Link>
            </div>
          ) : null}
        </div>
      ) : null}
    </section>
  );
}
