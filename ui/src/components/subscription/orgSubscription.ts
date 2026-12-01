import { apiErrorCode } from '../workitem/itemLookups';

/**
 * Whether a request for what an organization or its department owns was refused for want of the organization's
 * subscription. A team subscribed on its own meets this, and it isn't an error: there is just nothing to offer.
 */
export async function isUnsubscribedOrganization(error: unknown): Promise<boolean> {
  return (await apiErrorCode(error)) === 'ORGANIZATION_SUBSCRIPTION_REQUIRED';
}
