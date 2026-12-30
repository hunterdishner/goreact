# ADR 0003: Billing UI amounts from Stripe API

**Status:** Accepted  
**Date:** 2026-07-24  
**Issue:** [hunterdishner/sillplate#9](https://github.com/hunterdishner/sillplate/issues/9)  
**Related research:** `docs/wayfinder/research-stripe-price-from-api.md`

## Context

sillplate uses Stripe Checkout and Customer Portal with monthly/yearly price IDs in environment variables (`STRIPE_PRICE_ID`, `STRIPE_PRICE_ID_YEARLY`). Checkout charges the amount attached to those IDs in Stripe; the UI must show the same live amounts so operators can swap IDs on deploy without editing React constants (the homebatchapp anti-pattern).

The shell has two surfaces that display plan pricing:

1. **Marketing landing** — pricing section (`PricingTable` in marketing mode) on `/`.
2. **Authenticated billing** — `/subscription` (`BillingSection`) with Checkout and Customer Portal entry points.

Solo accounts only: no org admin gates, seat limits, or invite flows on billing UI.

## Decision

### Data source

| Concern | Source |
|---------|--------|
| Price IDs | Env vars (`STRIPE_PRICE_ID`, `STRIPE_PRICE_ID_YEARLY`) |
| Display amounts, currency, interval, product name | Stripe API via extended public config |
| Checkout line items | Server resolves env price ID for chosen billing interval (client never sends amounts) |

Extend `GET /stripe/config` (public, unauthenticated) as the single bootstrap for marketing and billing UIs. Add a `prices` map keyed by billing interval (`monthly`, `yearly`). Each entry includes `priceId`, `unitAmount` (Stripe minor units), `currency`, `interval`, `intervalCount`, and optional `productName` from `Price.Get` with `Expand: ["product"]`.

`billingOptions` lists intervals that have a configured env ID **and** a successful retrieve. Omit intervals when retrieve fails; do not invent fallback amounts.

Server-side: in-process TTL cache (~5–15 minutes) keyed by price ID. Parallel fetch when both intervals are configured. No hardcoded dollar constants in the React app for production display.

### Where live amounts appear

| Surface | Route | Component pattern | Amount usage |
|---------|-------|-------------------|--------------|
| Marketing pricing | `/` (landing, logged out) | `PricingTable mode="marketing"` | Monthly/yearly labels, savings % when both prices exist |
| Account billing | `/subscription` (authenticated) | `BillingSection` + `PricingTable` / tier cards | Same catalog; interval toggle; plan comparison before Checkout |

No other routes render plan dollar amounts. `/profile` shows account info only. `/dashboard` is entitlement-gated but does not display prices.

### Checkout and Customer Portal entry points

Both live on **`/subscription`** only (solo: no `RequireOrgAdmin` gate).

| Action | Trigger | API | UX |
|--------|---------|-----|-----|
| **Subscribe / upgrade** | User selects interval and starts Checkout | `POST /stripe/create-checkout-session` (or embedded-checkout equivalent) | Disabled when catalog has no usable price for the selected interval |
| **Manage subscription** | User opens Customer Portal | `POST /stripe/create-portal-session` | Shown when user has an active or past-due subscription (`subscription_status` from auth/status or `GET /stripe/subscription-status`) |

Marketing landing CTAs that lead to signup may link to `/login` or `/subscription` but do not start Checkout directly without authentication.

Post-Checkout return and sync follow the goangular/simulatedmedia pattern (`/subscription?billing=success` + `POST /stripe/sync-subscription`).

### Loading UX

While `GET /stripe/config` is in flight:

- Render **skeleton or muted placeholders** in price slots (tier cards, interval columns, savings line).
- **Never flash hardcoded dollar amounts** as a loading stand-in or optimistic default.
- Interval toggle and CTAs stay disabled or hidden until catalog resolves.

Shared catalog fetch may be hoisted (e.g. React context or query cache) so landing and `/subscription` do not duplicate requests when the user navigates between them in one session.

### Error and degraded UX

When Stripe is down, secret key unset, or price IDs are invalid/missing:

| State | User-visible behavior |
|-------|----------------------|
| Config fetch fails (network, 5xx) | **"Pricing unavailable"** (or equivalent copy) with **Retry** |
| Config returns empty `prices` / `billingOptions` | Same unavailable state; no fake `$X.XX` |
| Partial failure (one interval retrieve fails) | Show retrieved interval only; omit the failed column; do not show a price for the failed interval |

**Checkout CTA:** disabled whenever the catalog lacks a usable price for the selected billing interval or the config is in error state.

**Customer Portal:** still offered when the user **already has a subscription** (active, trialing, or past_due) even if live price display is unavailable. Portal manages an existing Stripe customer; it does not depend on current catalog amounts. Hide or disable Portal only when the user has no `stripe_customer_id` / no subscription to manage.

Marketing paid CTAs (e.g. "Get started") follow the same rule: disable or route to login without implying a price when catalog is empty.

### Solo scope

- `/subscription` is available to any authenticated user (drop simulatedmedia's `RequireOrgAdmin`).
- No seat count, invite-team, or org-tier messaging on billing UI.
- Entitlements are per user; unpaid users are directed to `/subscription` (not `/workspace`).

## Consequences

**Positive**

- Swapping `STRIPE_PRICE_ID` / `STRIPE_PRICE_ID_YEARLY` on deploy updates displayed amounts after cache TTL or process restart without frontend code changes.
- Single public config endpoint keeps marketing and billing in sync.
- Clear degradation path avoids misleading prices when Stripe is misconfigured.

**Negative / tradeoffs**

- Landing and billing depend on Stripe availability for price display (Checkout/portal already depend on Stripe server-side).
- Short TTL cache means rare same-ID Dashboard edits may lag up to the configured TTL.
- Savings and comparison copy require both intervals to retrieve successfully.

## Out of scope (this ADR)

- Trial length display (`STRIPE_TRIAL_DAYS` vs Price trial fields).
- Multi-currency or tax-inclusive display (Stripe Tax).
- Webhook-driven cache bust on `price.updated`.
- Implementation of backend cache helper or React components (covered by follow-up tickets).

## References

- `docs/wayfinder/research-stripe-price-from-api.md` — API shape, caching, failure matrix
- `docs/wayfinder/research-simulatedmedia-frontend-shell.md` — `/subscription`, `BillingSection`, `PricingTable` marketing mode, solo routing
