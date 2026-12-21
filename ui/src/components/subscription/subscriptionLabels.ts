import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { SubscriptionStatus, SubscriptionType } from './subscriptionStatus';

export function statusLabel(LL: TranslationFunctions, status: SubscriptionStatus): string {
  return {
    active: LL.subscriptionStatusActive,
    expiring: LL.subscriptionStatusExpiring,
    expired: LL.subscriptionStatusExpired,
    inactive: LL.subscriptionStatusInactive,
  }[status]();
}

/** the name of a type, or the type itself when it isn't one the app knows */
export function typeLabel(LL: TranslationFunctions, type: string): string {
  const labels: Record<SubscriptionType, () => string> = {
    user: LL.subscriptionTypeUser,
    team: LL.team,
    organization: LL.organization,
  };

  return labels[type as SubscriptionType]?.() ?? type;
}
