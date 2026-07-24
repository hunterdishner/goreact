import { BRAND_DOMAIN, BRAND_EMAIL, BRAND_NAME } from "../lib/brand";

export function TermsOfUsePage() {
  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <h1 className="text-3xl font-bold text-text">Terms of Use</h1>
      <p className="mt-2 text-sm text-text-muted">{BRAND_DOMAIN}</p>
      <div className="mt-8 space-y-4 text-sm leading-relaxed text-text-secondary">
        <p>
          These are placeholder terms of use for {BRAND_NAME} ({BRAND_DOMAIN}).
          Full legal text will be published here before launch.
        </p>
        <p>
          By using {BRAND_NAME}, you agree to use the service in compliance with
          applicable laws and not to misuse the platform or interfere with other
          users.
        </p>
        <p>
          Questions about these terms? Contact us at{" "}
          <a
            href={`mailto:${BRAND_EMAIL}`}
            className="text-brand-600 hover:text-brand-700"
          >
            {BRAND_EMAIL}
          </a>
          .
        </p>
      </div>
    </main>
  );
}
