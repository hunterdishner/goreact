import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { apiFetch, apiGet, clearCsrfCache } from "../lib/api";

export type AuthUser = {
  id: number;
  email: string;
  name?: string;
  picture?: string;
  subscription_status?: string | null;
  subscription_price_id?: string | null;
};

type AuthContextValue = {
  user: AuthUser | null;
  subscriptionStatus: string | null;
  loading: boolean;
  authenticated: boolean;
  hasSubscription: boolean;
  refresh: () => Promise<void>;
  logout: () => Promise<void>;
};

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [subscriptionStatus, setSubscriptionStatus] = useState<string | null>(
    null,
  );
  const [loading, setLoading] = useState(true);

  const refresh = useCallback(async () => {
    try {
      const res = await apiGet("/auth/status");
      if (!res.ok) {
        setUser(null);
        setSubscriptionStatus(null);
        return;
      }
      const data = (await res.json()) as {
        authenticated: boolean;
        user?: AuthUser;
      };
      if (data.authenticated && data.user) {
        setUser(data.user);
        setSubscriptionStatus(data.user.subscription_status ?? null);
        return;
      }
      setUser(null);
      setSubscriptionStatus(null);
    } catch {
      setUser(null);
      setSubscriptionStatus(null);
    }
  }, []);

  useEffect(() => {
    refresh().finally(() => setLoading(false));
  }, [refresh]);

  const logout = useCallback(async () => {
    try {
      await apiFetch("/auth/logout", { method: "POST" });
    } catch {
      // Clear local state even when the API is unreachable.
    } finally {
      clearCsrfCache();
      setUser(null);
      setSubscriptionStatus(null);
    }
  }, []);

  const hasSubscription =
    subscriptionStatus === "active" ||
    subscriptionStatus === "trialing" ||
    subscriptionStatus === "past_due";

  const value = useMemo(
    () => ({
      user,
      subscriptionStatus,
      loading,
      authenticated: user !== null,
      hasSubscription,
      refresh,
      logout,
    }),
    [user, subscriptionStatus, loading, hasSubscription, refresh, logout],
  );

  return (
    <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within AuthProvider");
  }
  return ctx;
}
