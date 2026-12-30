import { Link, Outlet } from "react-router-dom";
import { BRAND_DOMAIN, BRAND_NAME } from "../lib/brand";
import { BrandWordmark } from "./BrandWordmark";

export function MarketingLayout() {
  return (
    <div className="min-h-screen bg-surface-muted">
      <header className="brand-gradient text-text-on-brand shadow-sm">
        <div className="mx-auto flex max-w-5xl items-center justify-between px-4 py-3">
          <Link to="/" className="transition hover:opacity-90">
            <BrandWordmark onDark />
          </Link>
          <nav className="flex items-center gap-4 text-sm">
            <a href="#pricing" className="text-text-on-brand/90 hover:text-text-on-brand">
              Pricing
            </a>
            <Link
              to="/login"
              className="rounded-md bg-white/15 px-3 py-1.5 font-medium text-text-on-brand transition hover:bg-white/25"
            >
              Sign in
            </Link>
          </nav>
        </div>
      </header>
      <Outlet />
      <footer className="border-t border-border bg-surface py-8">
        <div className="mx-auto max-w-5xl px-4 text-center text-sm text-text-muted">
          <nav className="mb-3 flex items-center justify-center gap-4">
            <Link to="/privacy-policy" className="hover:text-text-secondary">
              Privacy Policy
            </Link>
            <Link to="/terms-of-use" className="hover:text-text-secondary">
              Terms of Use
            </Link>
          </nav>
          © {new Date().getFullYear()} {BRAND_NAME} · {BRAND_DOMAIN}
        </div>
      </footer>
    </div>
  );
}
