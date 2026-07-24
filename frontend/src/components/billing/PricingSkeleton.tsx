export function PricingSkeleton() {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <div className="rounded-lg border border-border bg-surface-muted p-4">
        <div className="h-4 w-20 animate-pulse rounded bg-border" />
        <div className="mt-3 h-8 w-24 animate-pulse rounded bg-border" />
        <div className="mt-2 h-3 w-full animate-pulse rounded bg-border" />
      </div>
      <div className="rounded-lg border border-border bg-surface-muted p-4">
        <div className="h-4 w-20 animate-pulse rounded bg-border" />
        <div className="mt-3 h-8 w-24 animate-pulse rounded bg-border" />
        <div className="mt-2 h-3 w-full animate-pulse rounded bg-border" />
      </div>
    </div>
  );
}
