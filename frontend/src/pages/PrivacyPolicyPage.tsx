import { BRAND_DOMAIN, BRAND_EMAIL, BRAND_NAME } from "../lib/brand";

export function PrivacyPolicyPage() {
  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <h1 className="text-3xl font-bold text-text">Privacy Policy</h1>
      <p className="mt-2 text-sm text-text-muted">{BRAND_DOMAIN}</p>
      <div className="mt-8 space-y-4 text-sm leading-relaxed text-text-secondary">
        <p>
          This is a placeholder privacy policy for {BRAND_NAME} ({BRAND_DOMAIN}).
          Full legal text will be published here before launch.
        </p>
        <p>
          {BRAND_NAME} respects your privacy. We collect only the information
          needed to operate the service, including account details and usage
          data required for authentication and billing.
        </p>
        <p>
          Questions about this policy? Contact us at{" "}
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
