// these match the statuses and types GET /api/subscriptions filters by
export const subscriptionStatuses = ['active', 'expiring', 'expired', 'inactive'] as const;
export const subscriptionTypes = ['user', 'team', 'organization'] as const;

export type SubscriptionStatus = (typeof subscriptionStatuses)[number];
export type SubscriptionType = (typeof subscriptionTypes)[number];

// SubscriptionExpiringDays in thunderdome/subscription.go, also named in the labels
const expiringMs = 30 * 24 * 60 * 60 * 1000;

export function subscriptionStatus(
  subscription: { active: boolean; expires: string },
  now: number = Date.now(),
): SubscriptionStatus {
  if (!subscription.active) return 'inactive';
  const left = new Date(subscription.expires).getTime() - now;
  if (left <= 0) return 'expired';

  return left <= expiringMs ? 'expiring' : 'active';
}

/** the filters named in the address, leaving out any that don't exist */
export function readSubscriptionFilters(): { status: string; type: string } {
  const params = new URLSearchParams(window.location.search);
  const known = (values: readonly string[], value: string | null) => (value && values.includes(value) ? value : '');

  return {
    status: known(subscriptionStatuses, params.get('status')),
    type: known(subscriptionTypes, params.get('type')),
  };
}

/** names the filters in the address, in place so that Back doesn't go through every choice */
export function writeSubscriptionFilters(filters: { status: string; type: string }): void {
  const url = new URL(window.location.href);
  for (const [name, value] of Object.entries(filters)) {
    if (value) {
      url.searchParams.set(name, value);
    } else {
      url.searchParams.delete(name);
    }
  }
  window.history.replaceState(window.history.state, '', url.pathname + url.search + url.hash);
}
