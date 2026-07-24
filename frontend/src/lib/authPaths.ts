export function authenticatedHomePath(hasSubscription: boolean): string {
  return hasSubscription ? "/dashboard" : "/subscription";
}

export function postLoginPath(
  subscriptionStatus?: string | null,
): string {
  const active =
    subscriptionStatus === "active" ||
    subscriptionStatus === "trialing" ||
    subscriptionStatus === "past_due";
  return authenticatedHomePath(active);
}
