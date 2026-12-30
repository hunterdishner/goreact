import { Link } from "react-router-dom";
import { useAuth } from "../context/AuthContext";

export function DashboardPage() {
  const { user, hasSubscription } = useAuth();

  return (
    <div className="rounded-xl border border-border bg-surface p-6 shadow-sm">
      <h1 className="text-2xl font-semibold text-text">Dashboard</h1>
      <p className="mt-2 text-sm text-text-muted">
        Authenticated home stub for sillplate.
      </p>
      {!hasSubscription ? (
        <p className="mt-4 rounded-md bg-amber-50 px-3 py-2 text-sm text-amber-900">
          No active subscription.{" "}
          <Link to="/subscription" className="font-medium underline">
            Choose a plan
          </Link>
          .
        </p>
      ) : (
        <p className="mt-4 text-sm text-text-secondary">
          Welcome back{user?.name ? `, ${user.name}` : ""}.
        </p>
      )}
    </div>
  );
}
