import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { API_UNAVAILABLE_MSG, isNetworkError } from "../lib/api";
import {
  fetchStripeConfig,
  type StripeConfig,
} from "../lib/stripe";

type StripeCatalogContextValue = {
  config: StripeConfig | null;
  loading: boolean;
  error: string | null;
  retry: () => void;
};

const StripeCatalogContext = createContext<StripeCatalogContextValue | null>(
  null,
);

export function StripeCatalogProvider({ children }: { children: ReactNode }) {
  const [config, setConfig] = useState<StripeConfig | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [attempt, setAttempt] = useState(0);

  const retry = useCallback(() => {
    setAttempt((n) => n + 1);
  }, []);

  useEffect(() => {
    let cancelled = false;

    async function load() {
      setLoading(true);
      setError(null);
      try {
        const data = await fetchStripeConfig();
        if (!cancelled) {
          setConfig(data);
        }
      } catch (err) {
        if (!cancelled) {
          setConfig(null);
          setError(
            isNetworkError(err)
              ? API_UNAVAILABLE_MSG
              : err instanceof Error
                ? err.message
                : "Pricing unavailable",
          );
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void load();
    return () => {
      cancelled = true;
    };
  }, [attempt]);

  const value = useMemo(
    () => ({ config, loading, error, retry }),
    [config, loading, error, retry],
  );

  return (
    <StripeCatalogContext.Provider value={value}>
      {children}
    </StripeCatalogContext.Provider>
  );
}

export function useStripeCatalog(): StripeCatalogContextValue {
  const ctx = useContext(StripeCatalogContext);
  if (!ctx) {
    throw new Error("useStripeCatalog must be used within StripeCatalogProvider");
  }
  return ctx;
}
