import { PricingPlaceholder } from "../components/PricingPlaceholder";
import { useAuth } from "../context/AuthContext";

export function SubscriptionPage() {
  const { subscriptionStatus } = useAuth();

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold text-text">Subscription</h1>
        <p className="mt-2 text-sm text-text-muted">
          Solo billing surface. Checkout and Customer Portal wire up in a follow-up.
        </p>
        {subscriptionStatus ? (
          <p className="mt-2 text-sm text-text-secondary">
            Status: <span className="font-medium">{subscriptionStatus}</span>
          </p>
        ) : null}
      </div>
      <PricingPlaceholder mode="billing" />
      <div className="rounded-xl border border-dashed border-border bg-surface-muted p-4 text-sm text-text-muted">
        Subscribe and manage buttons will call{" "}
        <code className="text-xs">POST /api/stripe/create-checkout-session</code> and{" "}
        <code className="text-xs">POST /api/stripe/create-portal-session</code> when the backend is ready.
      </div>
    </div>
  );
}
