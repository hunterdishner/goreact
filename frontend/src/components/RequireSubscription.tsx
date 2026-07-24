import { Navigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import type { ReactNode } from "react";

export function RequireSubscription({ children }: { children: ReactNode }) {
  const { hasSubscription, loading } = useAuth();

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center text-text-secondary">
        Loading…
      </div>
    );
  }

  if (!hasSubscription) {
    return <Navigate to="/subscription" replace />;
  }

  return children;
}
