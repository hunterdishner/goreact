import { Link } from "react-router-dom";
import { PricingPlaceholder } from "../components/PricingPlaceholder";
import { BRAND_DOMAIN, BRAND_NAME } from "../lib/brand";

export function LandingPage() {
  return (
    <div>
      <section className="mx-auto max-w-5xl px-4 py-16 text-center">
        <p className="text-sm font-medium uppercase tracking-wide text-brand-600">
          {BRAND_DOMAIN}
        </p>
        <h1 className="mt-3 text-4xl font-bold tracking-tight text-text sm:text-5xl">
          Welcome to {BRAND_NAME}
        </h1>
        <p className="mx-auto mt-4 max-w-2xl text-lg text-text-secondary">
          goreact application shell. Marketing polish and product features land in follow-up work.
        </p>
        <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
          <Link
            to="/login"
            className="rounded-md bg-brand-600 px-5 py-2.5 text-sm font-semibold text-text-on-brand shadow-sm transition hover:bg-brand-700"
          >
            Get started
          </Link>
          <a
            href="#pricing"
            className="rounded-md border border-border bg-surface px-5 py-2.5 text-sm font-semibold text-text-secondary transition hover:bg-surface-muted"
          >
            View pricing
          </a>
        </div>
      </section>

      <section className="border-t border-border bg-surface py-16">
        <div className="mx-auto max-w-5xl px-4">
          <h2 className="text-center text-2xl font-semibold text-text">Features</h2>
          <p className="mx-auto mt-2 max-w-xl text-center text-text-muted">
            Stub section for future marketing content.
          </p>
          <div className="mt-10 grid gap-6 sm:grid-cols-3">
            {["Fast setup", "Secure auth", "Stripe billing"].map((title) => (
              <div
                key={title}
                className="rounded-xl border border-border bg-surface-muted p-5 text-center"
              >
                <h3 className="font-semibold text-text">{title}</h3>
                <p className="mt-2 text-sm text-text-muted">Placeholder copy.</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      <section className="border-t border-border py-16">
        <div className="mx-auto max-w-5xl px-4">
          <PricingPlaceholder mode="marketing" />
        </div>
      </section>
    </div>
  );
}
