import { useEffect, useState } from "react";
import {
  API_UNAVAILABLE_MSG,
  apiGet,
  isNetworkError,
  readApiError,
} from "../lib/api";
import type { AuthUser } from "../context/AuthContext";
import { BRAND_NAME } from "../lib/brand";

export function ProfilePage() {
  const [profile, setProfile] = useState<AuthUser | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function loadProfile() {
      setLoading(true);
      setError(null);
      try {
        const res = await apiGet("/api/me");
        if (!res.ok) {
          throw new Error(await readApiError(res, "Could not load profile"));
        }
        const data = (await res.json()) as { user: AuthUser };
        if (!cancelled) {
          setProfile(data.user);
        }
      } catch (err) {
        if (!cancelled) {
          setProfile(null);
          setError(
            isNetworkError(err) ? API_UNAVAILABLE_MSG : (
              err instanceof Error ? err.message : "Could not load profile"
            ),
          );
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void loadProfile();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className="rounded-xl border border-border bg-surface p-6 shadow-sm">
      <h1 className="text-2xl font-semibold text-text">Profile</h1>
      <p className="mt-2 text-sm text-text-muted">
        Account settings for your {BRAND_NAME} account.
      </p>

      {loading ? (
        <p className="mt-6 text-sm text-text-secondary">Loading profile…</p>
      ) : null}

      {error ? (
        <p className="mt-6 rounded-md bg-red-50 px-3 py-2 text-sm text-red-700">
          {error}
        </p>
      ) : null}

      {!loading && !error && profile ? (
        <dl className="mt-6 space-y-4 text-sm">
          <div>
            <dt className="font-medium text-text-secondary">Name</dt>
            <dd className="mt-1 text-text">{profile.name?.trim() || "—"}</dd>
          </div>
          <div>
            <dt className="font-medium text-text-secondary">Email</dt>
            <dd className="mt-1 text-text">{profile.email}</dd>
          </div>
          {profile.subscription_status ? (
            <div>
              <dt className="font-medium text-text-secondary">Subscription</dt>
              <dd className="mt-1 text-text">{profile.subscription_status}</dd>
            </div>
          ) : null}
        </dl>
      ) : null}
    </div>
  );
}
