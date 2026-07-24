import { Link, Outlet, useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { authenticatedHomePath } from "../lib/authPaths";
import { BrandWordmark } from "./BrandWordmark";

export function AuthenticatedLayout() {
  const { user, logout, hasSubscription } = useAuth();
  const navigate = useNavigate();
  const homePath = authenticatedHomePath(hasSubscription);

  async function handleLogout() {
    await logout();
    navigate("/", { replace: true });
  }

  return (
    <div className="min-h-screen bg-surface-muted">
      <header className="brand-gradient text-text-on-brand shadow-sm">
        <div className="mx-auto flex max-w-5xl items-center justify-between gap-4 px-4 py-3">
          <Link to={homePath} className="shrink-0 transition hover:opacity-90">
            <BrandWordmark onDark />
          </Link>
          <nav className="flex items-center gap-4 text-sm">
            <Link to="/dashboard" className="text-text-on-brand/90 hover:text-text-on-brand">
              Dashboard
            </Link>
            <Link to="/profile" className="text-text-on-brand/90 hover:text-text-on-brand">
              Profile
            </Link>
            <Link
              to="/subscription"
              className="text-text-on-brand/90 hover:text-text-on-brand"
            >
              Subscription
            </Link>
            <button
              type="button"
              onClick={handleLogout}
              className="rounded-md bg-white/15 px-3 py-1.5 font-medium transition hover:bg-white/25"
            >
              Sign out
            </button>
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-5xl px-4 py-8">
        {user ? (
          <p className="mb-6 text-sm text-text-muted">
            Signed in as {user.email}
          </p>
        ) : null}
        <Outlet />
      </main>
    </div>
  );
}
