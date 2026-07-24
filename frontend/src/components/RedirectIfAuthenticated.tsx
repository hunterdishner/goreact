import { Navigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { postLoginPath } from "../lib/authPaths";
import type { ReactNode } from "react";

export function RedirectIfAuthenticated({ children }: { children: ReactNode }) {
  const { authenticated, loading, subscriptionStatus } = useAuth();

  if (loading) {
    return (
      <div className="flex min-h-screen items-center justify-center text-text-secondary">
        Loading…
      </div>
    );
  }

  if (authenticated) {
    return <Navigate to={postLoginPath(subscriptionStatus)} replace />;
  }

  return children;
}

export function GuestOnly({ children }: { children: ReactNode }) {
  return <RedirectIfAuthenticated>{children}</RedirectIfAuthenticated>;
}
