type PricingPlaceholderProps = {
  mode?: "marketing" | "billing";
};

export function PricingPlaceholder({ mode = "marketing" }: PricingPlaceholderProps) {
  return (
    <section
      id={mode === "marketing" ? "pricing" : undefined}
      className="rounded-xl border border-border bg-surface p-6 shadow-sm"
    >
      <h2 className="text-lg font-semibold text-text">
        {mode === "marketing" ? "Pricing" : "Your plan"}
      </h2>
      <p className="mt-2 text-sm text-text-muted">
        Live amounts load from Stripe via <code className="text-xs">GET /api/stripe/config</code>.
        No hardcoded prices in this shell.
      </p>
      <div className="mt-6 grid gap-4 sm:grid-cols-2">
        <div className="rounded-lg border border-border bg-surface-muted p-4">
          <div className="h-4 w-20 animate-pulse rounded bg-border" />
          <div className="mt-3 h-8 w-24 animate-pulse rounded bg-border" />
          <div className="mt-2 h-3 w-full animate-pulse rounded bg-border" />
        </div>
        <div className="rounded-lg border border-border bg-surface-muted p-4">
          <div className="h-4 w-20 animate-pulse rounded bg-border" />
          <div className="mt-3 h-8 w-24 animate-pulse rounded bg-border" />
          <div className="mt-2 h-3 w-full animate-pulse rounded bg-border" />
        </div>
      </div>
      <p className="mt-4 text-xs text-text-muted">
        Checkout and Customer Portal entry points will wire to the billing API in a follow-up.
      </p>
    </section>
  );
}
