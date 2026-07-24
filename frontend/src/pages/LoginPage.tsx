import { useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import {
  API_UNAVAILABLE_MSG,
  apiFetch,
  googleSignInURL,
  isNetworkError,
  readApiError,
} from "../lib/api";
import { BRAND_DOMAIN, BRAND_NAME } from "../lib/brand";
import { BrandWordmark } from "../components/BrandWordmark";

export function LoginPage() {
  const [searchParams] = useSearchParams();
  const next = searchParams.get("next") ?? "/dashboard";
  const error = searchParams.get("error");
  const [email, setEmail] = useState("");
  const [sent, setSent] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [formError, setFormError] = useState<string | null>(null);

  async function handleMagicLink(event: React.FormEvent) {
    event.preventDefault();
    setSubmitting(true);
    setFormError(null);
    try {
      const res = await apiFetch("/auth/magic-link", {
        method: "POST",
        body: JSON.stringify({ email, next }),
      });
      if (!res.ok) {
        throw new Error(
          await readApiError(res, "Could not send magic link"),
        );
      }
      setSent(true);
    } catch (err) {
      if (isNetworkError(err)) {
        setFormError(API_UNAVAILABLE_MSG);
      } else {
        setFormError(
          err instanceof Error ? err.message : "Something went wrong",
        );
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div className="min-h-screen bg-surface-muted">
      <div className="brand-gradient h-1.5" />
      <div className="mx-auto max-w-md px-4 py-8">
        <div className="mb-8 flex items-center justify-between">
          <BrandWordmark />
          <Link to="/" className="text-sm text-text-muted hover:text-text">
            Back to home
          </Link>
        </div>

        <div className="rounded-xl border border-border bg-surface p-6 shadow-sm">
          <h1 className="text-xl font-semibold text-text">Sign in to {BRAND_NAME}</h1>
          <p className="mt-1 text-sm text-text-muted">{BRAND_DOMAIN}</p>

          {error ? (
            <p className="mt-4 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
              Sign-in failed. Please try again.
            </p>
          ) : null}

          {sent ? (
            <p className="mt-6 text-sm text-text-secondary">
              Check your inbox for a sign-in link.
            </p>
          ) : (
            <div className="mt-6 space-y-4">
              <a
                href={googleSignInURL(next)}
                className="flex w-full items-center justify-center rounded-md border border-border bg-surface px-4 py-2.5 text-sm font-medium text-text transition hover:bg-surface-muted"
              >
                Continue with Google
              </a>

              <div className="relative text-center text-xs text-text-muted">
                <span className="bg-surface px-2">or</span>
                <div className="absolute inset-x-0 top-1/2 -z-10 border-t border-border" />
              </div>

              <form onSubmit={handleMagicLink} className="space-y-3">
                <label className="block text-sm font-medium text-text-secondary">
                  Email
                  <input
                    type="email"
                    required
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    className="mt-1 w-full rounded-md border border-border px-3 py-2 text-sm"
                    placeholder="you@example.com"
                    autoComplete="email"
                  />
                </label>
                {formError ? (
                  <p className="text-sm text-red-600">{formError}</p>
                ) : null}
                <button
                  type="submit"
                  disabled={submitting}
                  className="w-full rounded-md bg-brand-600 px-4 py-2.5 text-sm font-semibold text-text-on-brand transition hover:bg-brand-700 disabled:opacity-60"
                >
                  {submitting ? "Sending…" : "Email me a sign-in link"}
                </button>
              </form>
            </div>
          )}
        </div>

        <p className="mt-6 text-center text-xs text-text-muted">
          By signing in, you agree to our{" "}
          <Link to="/terms-of-use" className="text-brand-600 hover:text-brand-700">
            Terms of Use
          </Link>{" "}
          and{" "}
          <Link to="/privacy-policy" className="text-brand-600 hover:text-brand-700">
            Privacy Policy
          </Link>
          .
        </p>
      </div>
    </div>
  );
}
