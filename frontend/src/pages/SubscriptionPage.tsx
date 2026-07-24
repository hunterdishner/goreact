import { useCallback, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { PricingSection } from "../components/PricingSection";
import { useAuth } from "../context/AuthContext";
import { useStripeCatalog } from "../context/StripeCatalogContext";
import {
  catalogAvailable,
  createCheckoutSession,
  createPortalSession,
  hasUsablePrice,
  syncSubscription,
  type BillingInterval,
} from "../lib/stripe";

export function SubscriptionPage() {
  const { subscriptionStatus, hasSubscription, refresh } = useAuth();
  const { config, loading: catalogLoading } = useStripeCatalog();
  const [searchParams, setSearchParams] = useSearchParams();
  const [interval, setInterval] = useState<BillingInterval>("monthly");
  const [checkoutLoading, setCheckoutLoading] = useState(false);
  const [portalLoading, setPortalLoading] = useState(false);
  const [syncing, setSyncing] = useState(false);
  const [actionError, setActionError] = useState("");

  const checkoutEnabled =
    !catalogLoading &&
    catalogAvailable(config) &&
    hasUsablePrice(config, interval);

  const runBillingSync = useCallback(async () => {
    setSyncing(true);
    setActionError("");
    try {
      await syncSubscription();
      await refresh();
    } catch (err) {
      setActionError(
        err instanceof Error ? err.message : "Failed to sync subscription",
      );
    } finally {
      setSyncing(false);
    }
  }, [refresh]);

  useEffect(() => {
    if (searchParams.get("billing") !== "success") {
      return;
    }
    let cancelled = false;
    void (async () => {
      await runBillingSync();
      if (!cancelled) {
        const next = new URLSearchParams(searchParams);
        next.delete("billing");
        setSearchParams(next, { replace: true });
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [searchParams, setSearchParams, runBillingSync]);

  async function handleCheckout() {
    if (!checkoutEnabled) {
      return;
    }
    setCheckoutLoading(true);
    setActionError("");
    try {
      const url = await createCheckoutSession(interval);
      window.location.href = url;
    } catch (err) {
      setActionError(
        err instanceof Error ? err.message : "Failed to start checkout",
      );
      setCheckoutLoading(false);
    }
  }

  async function handlePortal() {
    setPortalLoading(true);
    setActionError("");
    try {
      const url = await createPortalSession();
      window.location.href = url;
    } catch (err) {
      setActionError(
        err instanceof Error ? err.message : "Failed to open billing portal",
      );
      setPortalLoading(false);
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-text">Subscription</h1>
        <p className="mt-2 text-sm text-text-muted">
          Choose a billing interval and subscribe, or manage an existing plan.
        </p>
        {subscriptionStatus ? (
          <p className="mt-2 text-sm text-text-secondary">
            Status: <span className="font-medium">{subscriptionStatus}</span>
          </p>
        ) : null}
      </div>

      {syncing ? (
        <p className="text-sm text-text-muted">Activating your subscription…</p>
      ) : null}
      {actionError ? (
        <p className="text-sm text-red-600">{actionError}</p>
      ) : null}

      <PricingSection
        mode="billing"
        interval={interval}
        onIntervalChange={setInterval}
      />

      <div className="flex flex-wrap gap-3">
        <button
          type="button"
          disabled={!checkoutEnabled || checkoutLoading || syncing}
          onClick={() => void handleCheckout()}
          className="rounded-md bg-brand-600 px-5 py-2.5 text-sm font-semibold text-text-on-brand shadow-sm transition hover:bg-brand-700 disabled:cursor-not-allowed disabled:opacity-50"
        >
          {checkoutLoading ? "Starting checkout…" : "Subscribe"}
        </button>

        {hasSubscription ? (
          <button
            type="button"
            disabled={portalLoading || syncing}
            onClick={() => void handlePortal()}
            className="rounded-md border border-border bg-surface px-5 py-2.5 text-sm font-semibold text-text-secondary transition hover:bg-surface-muted disabled:cursor-not-allowed disabled:opacity-50"
          >
            {portalLoading ? "Opening portal…" : "Manage subscription"}
          </button>
        ) : null}
      </div>
    </div>
  );
}
