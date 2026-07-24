import { useAuth } from "../context/AuthContext";

export function ProfilePage() {
  const { user } = useAuth();

  return (
    <div className="rounded-xl border border-border bg-surface p-6 shadow-sm">
      <h1 className="text-2xl font-semibold text-text">Profile</h1>
      <p className="mt-2 text-sm text-text-muted">
        Account settings stub. No billing amounts on this page.
      </p>
      <dl className="mt-6 space-y-4 text-sm">
        <div>
          <dt className="font-medium text-text-secondary">Name</dt>
          <dd className="mt-1 text-text">{user?.name ?? "—"}</dd>
        </div>
        <div>
          <dt className="font-medium text-text-secondary">Email</dt>
          <dd className="mt-1 text-text">{user?.email ?? "—"}</dd>
        </div>
      </dl>
    </div>
  );
}
